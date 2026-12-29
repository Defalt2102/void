package chatbot

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
	"github.com/kitecloud/kite/kite-service/pkg/plugin/chatbot/llm"
	"github.com/kitecloud/kite/kite-service/pkg/provider"
	"github.com/stretchr/testify/require"
)

const (
	testApp     = "app"
	guildID     = discord.GuildID(100)
	otherGuild  = discord.GuildID(101)
	general     = discord.ChannelID(200)
	random      = discord.ChannelID(201)
	private     = discord.ChannelID(202)
	botID       = discord.UserID(300)
	timo        = discord.UserID(301)
	mia         = discord.UserID(302)
	ownerID     = discord.UserID(303)
	adminRoleID = discord.RoleID(400)
)

func testConfig() Config {
	return Config{
		Enabled:      true,
		LiveRequests: true,
		AppIDs:       []string{testApp},
		GuildIDs:     []string{guildID.String()},
		Model:        "test",
		Models:       map[string]ModelConfig{"test": {Provider: llm.KindMock}, "other": {Provider: llm.KindMock}},
		Generation:   GenerationConfig{Temperature: 0.85, TopP: 0.92, TopK: 50, RepetitionPenalty: 1.05, MaxTokens: 300},
		Context: ContextConfig{
			Budget: 16384, System: 2900, ServerLore: 1000, PersonalMemory: 1000, Summary: 1000, RecentMessages: 8300,
			CurrentMessage: 1000, OutputReserve: 300, Formatting: 884, ChannelMessages: 50, AuthorMessages: 10,
		},
		Memory:   MemoryConfig{Learn: true, MinConfidence: 0.7, SummaryEvery: 30, PerMember: 20, PerServer: 100, MaxRecalled: 10, UnrelatedPercent: 100, RetentionDays: 30},
		Behavior: BehaviorConfig{Debounce: 2 * time.Second, UserCooldown: 5 * time.Second, RequestTimeout: 90 * time.Second, SpontaneousCooldown: 10 * time.Minute},
	}
}

// memStore is a Store in memory, for one app.
type memStore struct {
	mu       sync.Mutex
	guilds   map[discord.GuildID]GuildSettings
	channels map[discord.ChannelID]Channel
	messages []Message
	memories []Memory
	optOuts  map[discord.UserID]bool
	usage    []Usage
	states   map[discord.GuildID]GuildState
	people   map[discord.UserID]Person
	plans    []Plan
}

func newMemStore() *memStore {
	return &memStore{
		guilds:   map[discord.GuildID]GuildSettings{},
		channels: map[discord.ChannelID]Channel{},
		optOuts:  map[discord.UserID]bool{},
		states:   map[discord.GuildID]GuildState{},
		people:   map[discord.UserID]Person{},
	}
}

func (s *memStore) lock() func() { s.mu.Lock(); return s.mu.Unlock }

func (s *memStore) ChatbotGuild(_ context.Context, _ string, id discord.GuildID) (GuildSettings, error) {
	defer s.lock()()
	return s.guilds[id], nil
}

func (s *memStore) SetChatbotGuild(_ context.Context, _ string, id discord.GuildID, g GuildSettings) error {
	defer s.lock()()
	s.guilds[id] = g
	return nil
}

func (s *memStore) ResetChatbotGuild(_ context.Context, _ string, id discord.GuildID) error {
	defer s.lock()()
	delete(s.guilds, id)
	for k, ch := range s.channels {
		if ch.GuildID == id {
			delete(s.channels, k)
		}
	}
	s.messages = slices.DeleteFunc(s.messages, func(m Message) bool { return m.GuildID == id })
	s.memories = slices.DeleteFunc(s.memories, func(m Memory) bool { return m.GuildID == id })
	return nil
}

func (s *memStore) channel(guild discord.GuildID, id discord.ChannelID) Channel {
	ch, ok := s.channels[id]
	if !ok {
		ch = Channel{ID: id, GuildID: guild}
	}
	return ch
}

func (s *memStore) ChatbotChannel(_ context.Context, _ string, guild discord.GuildID, id discord.ChannelID) (Channel, error) {
	defer s.lock()()
	return s.channel(guild, id), nil
}

func (s *memStore) ChatbotChannels(_ context.Context, _ string, guild discord.GuildID) ([]Channel, error) {
	defer s.lock()()
	var res []Channel
	for _, ch := range s.channels {
		if ch.GuildID == guild {
			res = append(res, ch)
		}
	}
	return res, nil
}

func (s *memStore) SetChatbotChannelSettings(_ context.Context, _ string, guild discord.GuildID, id discord.ChannelID, settings ChannelSettings) error {
	defer s.lock()()
	ch := s.channel(guild, id)
	ch.Settings = settings
	s.channels[id] = ch
	return nil
}

func (s *memStore) TrackChatbotChannel(_ context.Context, _ string, guild discord.GuildID, id discord.ChannelID) error {
	defer s.lock()()
	ch := s.channel(guild, id)
	ch.Tracked = true
	s.channels[id] = ch
	return nil
}

func (s *memStore) SetChatbotChannelSummary(_ context.Context, _ string, id discord.ChannelID, summary string, previous, until discord.MessageID) error {
	defer s.lock()()
	if ch, ok := s.channels[id]; ok && ch.SummaryUntil == previous {
		ch.Summary, ch.SummaryUntil = summary, until
		s.channels[id] = ch
	}
	return nil
}

func (s *memStore) ClearChatbotChannel(_ context.Context, _ string, guild discord.GuildID, id discord.ChannelID, until discord.MessageID) error {
	defer s.lock()()
	ch := s.channel(guild, id)
	ch.Summary, ch.SummaryUntil, ch.ClearedUntil = "", until, until
	s.channels[id] = ch
	s.messages = slices.DeleteFunc(s.messages, func(m Message) bool { return m.ChannelID == id && m.ID <= until })
	return nil
}

func (s *memStore) SaveChatbotMessage(_ context.Context, _ string, msg Message) error {
	defer s.lock()()
	if !s.optOuts[msg.AuthorID] && !slices.ContainsFunc(s.messages, func(m Message) bool { return m.ID == msg.ID }) {
		s.messages = append(s.messages, msg)
		slices.SortFunc(s.messages, func(a, b Message) int { return cmp.Compare(b.ID, a.ID) })
	}
	return nil
}

func (s *memStore) EditChatbotMessage(_ context.Context, _ string, id discord.MessageID, content string) error {
	defer s.lock()()
	for i := range s.messages {
		if s.messages[i].ID == id {
			s.messages[i].Content = content
		}
	}
	return nil
}

func (s *memStore) DeleteChatbotMessages(_ context.Context, _ string, ids []discord.MessageID) error {
	defer s.lock()()
	s.messages = slices.DeleteFunc(s.messages, func(m Message) bool { return slices.Contains(ids, m.ID) })
	s.memories = slices.DeleteFunc(s.memories, func(m Memory) bool { return !m.Explicit && slices.Contains(ids, m.MessageID) })
	return nil
}

func (s *memStore) find(limit int, match func(Message) bool) []Message {
	defer s.lock()()
	var res []Message
	for _, m := range s.messages {
		if len(res) < limit && match(m) {
			res = append(res, m)
		}
	}
	return res
}

func (s *memStore) ChatbotMessages(_ context.Context, _ string, id discord.ChannelID, until discord.MessageID, limit int) ([]Message, error) {
	return s.find(limit, func(m Message) bool { return m.ChannelID == id && m.ID <= until }), nil
}

func (s *memStore) ChatbotMessage(_ context.Context, _ string, channel discord.ChannelID, id discord.MessageID) (*Message, error) {
	if list := s.find(1, func(m Message) bool { return m.ChannelID == channel && m.ID == id }); len(list) > 0 {
		return &list[0], nil
	}
	return nil, nil
}

func (s *memStore) ChatbotAuthorMessages(_ context.Context, _ string, guild discord.GuildID, author discord.UserID, before discord.MessageID, limit int) ([]Message, error) {
	return s.find(limit, func(m Message) bool { return m.GuildID == guild && m.AuthorID == author && m.ID < before }), nil
}

func (s *memStore) DeleteChatbotMessagesBefore(_ context.Context, before time.Time) error {
	defer s.lock()()
	s.messages = slices.DeleteFunc(s.messages, func(m Message) bool { return m.CreatedAt.Before(before) })
	return nil
}

func (s *memStore) ChatbotMemories(_ context.Context, _ string, guild discord.GuildID, user discord.UserID) ([]Memory, error) {
	defer s.lock()()
	var res []Memory
	for _, m := range s.memories {
		if m.GuildID == guild && m.UserID == user {
			res = append(res, m)
		}
	}
	return res, nil
}

func (s *memStore) SaveChatbotMemory(_ context.Context, _ string, memory Memory) error {
	defer s.lock()()
	s.memories = append(slices.DeleteFunc(s.memories, func(m Memory) bool { return m.ID == memory.ID }), memory)
	return nil
}

func (s *memStore) DeleteChatbotMemory(_ context.Context, _ string, guild discord.GuildID, user discord.UserID, id string) error {
	defer s.lock()()
	s.memories = slices.DeleteFunc(s.memories, func(m Memory) bool { return m.GuildID == guild && m.UserID == user && m.ID == id })
	return nil
}

func (s *memStore) DeleteChatbotUserData(_ context.Context, _ string, user discord.UserID) error {
	defer s.lock()()
	s.messages = slices.DeleteFunc(s.messages, func(m Message) bool { return m.AuthorID == user })
	s.memories = slices.DeleteFunc(s.memories, func(m Memory) bool { return m.UserID == user })
	delete(s.people, user)
	s.plans = slices.DeleteFunc(s.plans, func(p Plan) bool { return p.UserID == user })
	return nil
}

func (s *memStore) ChatbotOptedOut(_ context.Context, _ string, user discord.UserID) (bool, error) {
	defer s.lock()()
	return s.optOuts[user], nil
}

func (s *memStore) SetChatbotOptedOut(_ context.Context, _ string, user discord.UserID, out bool) error {
	defer s.lock()()
	s.optOuts[user] = out
	return nil
}

func (s *memStore) StartChatbotUsage(_ context.Context, _ string, u Usage) (int64, error) {
	defer s.lock()()
	s.usage = append(s.usage, u)
	return int64(len(s.usage) - 1), nil
}

func (s *memStore) FinishChatbotUsage(_ context.Context, id int64, u Usage) error {
	defer s.lock()()
	s.usage[id] = u
	return nil
}

func (s *memStore) ChatbotUsage(_ context.Context, _ string, _ discord.GuildID, since time.Time) (UsageTotals, error) {
	defer s.lock()()
	var res UsageTotals
	for _, u := range s.usage {
		if u.CreatedAt.Before(since) {
			continue
		}
		res.Requests++
		res.InputTokens += int64(u.InputTokens)
		res.OutputTokens += int64(u.OutputTokens)
		res.CostUSD += u.CostUSD
	}
	return res, nil
}

// fakeDiscord is a server with two channels everyone can read and a private
// one.
type fakeDiscord struct {
	provider.MockDiscordProvider
	mu      sync.Mutex
	nextID  discord.MessageID
	sent    []api.SendMessageData
	typing  int
	history []discord.Message
	replies []api.InteractionResponseData
	reacted map[discord.MessageID]string
}

func (d *fakeDiscord) CreateMessageReaction(_ context.Context, _ discord.ChannelID, id discord.MessageID, emoji discord.APIEmoji) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.reacted == nil {
		d.reacted = make(map[discord.MessageID]string)
	}
	d.reacted[id] = string(emoji)
	return nil
}

func (d *fakeDiscord) Guild(context.Context, discord.GuildID) (*discord.Guild, error) {
	return &discord.Guild{ID: guildID, OwnerID: ownerID}, nil
}

func (d *fakeDiscord) GuildRoles(context.Context, discord.GuildID) ([]discord.Role, error) {
	return []discord.Role{
		{ID: discord.RoleID(guildID), Permissions: discord.PermissionViewChannel},
		{ID: adminRoleID, Permissions: discord.PermissionManageGuild},
	}, nil
}

func (d *fakeDiscord) Role(ctx context.Context, guild discord.GuildID, id discord.RoleID) (*discord.Role, error) {
	roles, _ := d.GuildRoles(ctx, guild)
	for _, r := range roles {
		if r.ID == id {
			return &r, nil
		}
	}
	return nil, errors.New("not found")
}

func (d *fakeDiscord) Channel(_ context.Context, id discord.ChannelID) (*discord.Channel, error) {
	ch := &discord.Channel{ID: id, GuildID: guildID, Name: fmt.Sprintf("channel-%d", id)}
	if id == private {
		ch.Overwrites = []discord.Overwrite{{ID: discord.Snowflake(guildID), Type: discord.OverwriteRole, Deny: discord.PermissionViewChannel}}
	}
	return ch, nil
}

func (d *fakeDiscord) APIRequest(_ context.Context, req provider.DiscordAPIRequest) ([]byte, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	switch {
	case req.Path == "users/@me":
		return json.Marshal(discord.User{ID: botID, Bot: true})
	case strings.HasSuffix(req.Path, "/typing"):
		d.typing++
		return nil, nil
	case strings.Contains(req.Path, "/messages?"):
		return json.Marshal(d.history)
	}
	return nil, fmt.Errorf("unexpected request %s", req.Path)
}

func (d *fakeDiscord) newID() discord.MessageID {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.nextID++
	return d.nextID
}

func (d *fakeDiscord) CreateMessage(_ context.Context, channel discord.ChannelID, data api.SendMessageData) (*discord.Message, error) {
	id := d.newID()
	d.mu.Lock()
	defer d.mu.Unlock()
	d.sent = append(d.sent, data)
	return &discord.Message{ID: id, ChannelID: channel, Content: data.Content, Author: discord.User{ID: botID, Bot: true}}, nil
}

func (d *fakeDiscord) CreateInteractionResponse(_ context.Context, _ discord.InteractionID, _ string, r api.InteractionResponse) (*provider.InteractionResponseResource, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.replies = append(d.replies, *r.Data)
	return nil, nil
}

type fakeContext struct {
	context.Context
	provider.ValueProvider
	discord *fakeDiscord
}

func (c *fakeContext) Discord() provider.DiscordProvider { return c.discord }

// fakeModel answers chats with reply, and requests for a digest with digest.
type fakeModel struct {
	mu       sync.Mutex
	requests []llm.Request
	digests  []llm.Request
	running  int
	parallel int
	delay    time.Duration
	reply    string
	digest   string
	// panics is for requests for a digest.
	panics bool
	err    error
}

func (m *fakeModel) Generate(ctx context.Context, req llm.Request) (*llm.Response, error) {
	m.mu.Lock()
	m.running++
	m.parallel = max(m.parallel, m.running)
	isDigest := strings.HasPrefix(req.Messages[0].Content, "You keep the notes")
	text := m.reply
	if isDigest {
		m.digests = append(m.digests, req)
		text = m.digest
	} else {
		m.requests = append(m.requests, req)
	}
	err, panics := m.err, m.panics && isDigest
	m.mu.Unlock()
	defer func() { m.mu.Lock(); m.running--; m.mu.Unlock() }()
	if panics {
		panic("test")
	}

	select {
	case <-time.After(m.delay):
	case <-ctx.Done():
		return nil, &llm.Error{Kind: llm.ErrorTimeout, Message: "timeout"}
	}
	if err != nil {
		return nil, err
	}
	return &llm.Response{Text: text, InputTokens: 100, OutputTokens: 10}, nil
}

// prompts is everything the model was sent with a request.
func prompts(req llm.Request) string {
	var b strings.Builder
	for _, m := range req.Messages {
		b.WriteString(string(m.Role) + "| " + m.Content + "\n")
	}
	return b.String()
}

type bot struct {
	t       *testing.T
	c       plugin.Context
	i       *instance
	store   *memStore
	discord *fakeDiscord
	model   *fakeModel
}

// newBot is on in the server. It has to be made in a synctest bubble, so time
// passes by itself when everything waits.
func newBot(t *testing.T, cfg Config) *bot {
	require.NoError(t, cfg.Validate())
	// The bubble's clock starts before Discord's IDs do.
	time.Sleep(time.Until(time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)))
	b := &bot{
		t:       t,
		store:   newMemStore(),
		discord: &fakeDiscord{nextID: discord.MessageID(discord.NewSnowflake(time.Now()))},
		model:   &fakeModel{reply: "Hello~ (＾▽＾)", delay: time.Second},
	}
	b.store.guilds[guildID] = GuildSettings{Enabled: true}
	b.c = &fakeContext{Context: t.Context(), discord: b.discord}
	p := NewPlugin(cfg, b.store)
	for name, m := range p.models {
		if m.problem == "" {
			m.provider = b.model
			p.models[name] = m
		}
	}
	go RunCleanup(t.Context(), b.store, cfg.Memory)
	synctest.Wait()
	i, err := p.Instance(t.Context(), testApp, nil)
	require.NoError(t, err)
	b.i = i.(*instance)
	t.Cleanup(func() { b.i.Close() })
	return b
}

// sleep lets time pass. The fakes' locks and Wait order what the test does with
// their fields before and after it with what the chatbot does in the meantime.
func (b *bot) sleep(d time.Duration) {
	for _, mu := range []*sync.Mutex{&b.store.mu, &b.discord.mu, &b.model.mu} {
		mu.Lock()
		mu.Unlock() //nolint:staticcheck // Only for the order.
	}
	time.Sleep(d)
	synctest.Wait()
}

func (b *bot) message(channel discord.ChannelID, author discord.UserID, content string) *gateway.MessageCreateEvent {
	return &gateway.MessageCreateEvent{Message: discord.Message{
		ID:        b.discord.newID(),
		GuildID:   guildID,
		ChannelID: channel,
		Content:   content,
		Author:    discord.User{ID: author, Username: fmt.Sprintf("user%d", author)},
	}}
}

func mention(e *gateway.MessageCreateEvent) *gateway.MessageCreateEvent {
	e.Mentions = []discord.GuildUser{{User: discord.User{ID: botID, Username: "Nuggette"}}}
	e.Content = "<@300> " + e.Content
	return e
}

func (b *bot) send(e gateway.Event) {
	b.t.Helper()
	require.NoError(b.t, b.i.HandleEvent(b.c, e))
}

func (b *bot) sent() []string {
	b.discord.mu.Lock()
	defer b.discord.mu.Unlock()
	var res []string
	for _, m := range b.discord.sent {
		res = append(res, m.Content)
	}
	return res
}

// ai runs an /ai command and returns the reply.
func (b *bot) ai(user discord.UserID, channel discord.ChannelID, name string, options map[string]any) string {
	b.t.Helper()
	sub := discord.CommandInteractionOption{Name: name, Type: discord.SubcommandOptionType}
	for k, v := range options {
		raw, err := json.Marshal(v)
		require.NoError(b.t, err)
		o := discord.CommandInteractionOption{Name: k, Value: raw}
		sub.Options = append(sub.Options, o)
	}
	member := &discord.Member{User: discord.User{ID: user}}
	if user == mia {
		member.RoleIDs = []discord.RoleID{adminRoleID}
	}
	err := b.i.HandleCommand(b.c, &gateway.InteractionCreateEvent{InteractionEvent: discord.InteractionEvent{
		ID: discord.InteractionID(b.discord.newID()), GuildID: guildID, ChannelID: channel, Member: member,
		Data: &discord.CommandInteraction{Name: "ai", Options: discord.CommandInteractionOptions{sub}},
	}})
	require.NoError(b.t, err)
	b.discord.mu.Lock()
	defer b.discord.mu.Unlock()
	reply := b.discord.replies[len(b.discord.replies)-1]
	require.Equal(b.t, discord.EphemeralMessage, reply.Flags, "only who used it sees the reply")
	require.NotNil(b.t, reply.AllowedMentions)
	require.Empty(b.t, reply.AllowedMentions.Parse)
	require.LessOrEqual(b.t, len([]rune(reply.Content.Val)), maxMessageLength)
	return reply.Content.Val
}

func (s *memStore) ChatbotDirectReplies(_ context.Context, _ string, id discord.ChannelID, since time.Time) (int, error) {
	defer s.lock()()
	n := 0
	for _, u := range s.usage {
		if u.ChannelID == id && !u.GuildID.IsValid() && u.Purpose == purposeChat && u.Status == usageOK && !u.CreatedAt.Before(since) {
			n++
		}
	}
	return n, nil
}

func (s *memStore) DeleteExpiredChatbotMemories(_ context.Context, now time.Time) error {
	defer s.lock()()
	s.memories = slices.DeleteFunc(s.memories, func(m Memory) bool { return m.expired(now) })
	return nil
}

func (s *memStore) ChatbotState(_ context.Context, _ string, id discord.GuildID) (GuildState, error) {
	defer s.lock()()
	return s.states[id], nil
}

func (s *memStore) SetChatbotState(_ context.Context, _ string, id discord.GuildID, state GuildState) error {
	defer s.lock()()
	s.states[id] = state
	return nil
}

func (s *memStore) ChatbotPerson(_ context.Context, _ string, _ discord.GuildID, id discord.UserID) (*Person, error) {
	defer s.lock()()
	if p, ok := s.people[id]; ok {
		return &p, nil
	}
	return nil, nil
}

func (s *memStore) SaveChatbotPerson(_ context.Context, _ string, p Person) error {
	defer s.lock()()
	if !s.optOuts[p.UserID] {
		s.people[p.UserID] = p
	}
	return nil
}

func (s *memStore) ChatbotBirthdays(context.Context, string, discord.GuildID) ([]Person, error) {
	defer s.lock()()
	var res []Person
	for _, p := range s.people {
		if p.Birthday.known() {
			res = append(res, p)
		}
	}
	slices.SortFunc(res, func(a, b Person) int { return cmp.Compare(a.UserID, b.UserID) })
	return res, nil
}

func (s *memStore) ChatbotPlans(_ context.Context, _ string, _ discord.GuildID, user discord.UserID) ([]Plan, error) {
	defer s.lock()()
	var res []Plan
	for _, p := range s.plans {
		if !user.IsValid() || p.UserID == user {
			res = append(res, p)
		}
	}
	slices.SortFunc(res, func(a, b Plan) int { return a.DueAt.Compare(b.DueAt) })
	return res, nil
}

func (s *memStore) SaveChatbotPlan(_ context.Context, _ string, plan Plan) error {
	defer s.lock()()
	if !s.optOuts[plan.UserID] {
		s.plans = append(slices.DeleteFunc(s.plans, func(p Plan) bool { return p.ID == plan.ID }), plan)
	}
	return nil
}

func (s *memStore) DeleteChatbotPlan(_ context.Context, _ string, id string) error {
	defer s.lock()()
	s.plans = slices.DeleteFunc(s.plans, func(p Plan) bool { return p.ID == id })
	return nil
}
