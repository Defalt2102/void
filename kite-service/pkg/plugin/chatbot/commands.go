package chatbot

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/utils/json/option"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
	gonanoid "github.com/matoous/go-nanoid/v2"
)

const memoriesPerPage = 8

// newMemoryID is short, as members type it to forget a memory.
func newMemoryID() string {
	return gonanoid.MustGenerate("0123456789abcdefghijklmnopqrstuvwxyz", 8)
}

func choices(values ...string) []discord.StringChoice {
	var res []discord.StringChoice
	for i := 0; i < len(values); i += 2 {
		res = append(res, discord.StringChoice{Name: values[i], Value: values[i+1]})
	}
	return res
}

// Commands is one command for everyone. Discord can only limit who sees a
// whole command, so its admin parts check permissions themselves, see
// adminCommands.
func (p *Plugin) Commands() []plugin.Command {
	channel := func(description string) *discord.ChannelOption {
		return &discord.ChannelOption{OptionName: "channel", Description: description}
	}
	about := &discord.StringOption{
		OptionName:  "about",
		Description: "You by default. The server's memories can only be changed by admins.",
		Choices:     choices("Me", "me", "The server", "server"),
	}
	var models []discord.StringChoice
	for _, name := range slices.Sorted(maps.Keys(p.cfg.Models)) {
		if len(models) < 25 {
			models = append(models, discord.StringChoice{Name: name, Value: name})
		}
	}

	sub := func(name, description string, options ...discord.CommandOptionValue) *discord.SubcommandOption {
		return &discord.SubcommandOption{OptionName: name, Description: description, Options: options}
	}
	contexts := []discord.InteractionContext{discord.InteractionContextGuild}
	if p.cfg.DirectMessages {
		// So members can see and delete what it remembers from there.
		contexts = append(contexts, discord.InteractionContextBotDM)
	}
	return []plugin.Command{{
		ID: "cmd_ai",
		Data: api.CreateCommandData{
			Name:        "ai",
			Description: "Manage the chatbot and what it remembers",
			Contexts:    contexts,
			Options: discord.CommandOptions{
				sub("enable", "Turn the chatbot on (admins)",
					channel("Make this an AI channel. It answers mentions and replies in all channels without one."),
					&discord.StringOption{
						OptionName:  "mode",
						Description: "What it answers in the channel, every message by default",
						Choices:     choices("Every message", "all", "Mentions and replies", "mentions"),
					}),
				sub("disable", "Turn the chatbot off (admins)", channel("Only turn it off in this channel")),
				sub("status", "Show if the chatbot works (admins)"),
				sub("settings", "Show or change settings (admins)",
					&discord.IntegerOption{OptionName: "cooldown", Description: "Seconds between answers to the same member", Min: option.NewInt(0), Max: option.NewInt(3600)},
					&discord.BooleanOption{OptionName: "learn", Description: "Remember facts from conversations"},
					&discord.IntegerOption{OptionName: "initiative", Description: "Messages a day it may write by itself, 0 to turn it off", Min: option.NewInt(0), Max: option.NewInt(maxInitiatives)},
					&discord.StringOption{
						OptionName:  "kaomojis",
						Description: "How often it uses kaomojis",
						Choices:     choices("In every message", KaomojisAlways, "Sometimes", KaomojisSometimes, "Up to the model", KaomojisModel),
					},
					channel("The channel to change spontaneous and memories for, this one by default"),
					&discord.IntegerOption{OptionName: "spontaneous", Description: "Chance in percent to join in without being asked, 0 to turn it off", Min: option.NewInt(0), Max: option.NewInt(100)},
					&discord.StringOption{
						OptionName:  "memories",
						Description: "If what's said in the channel can come up in other channels",
						Choices:     choices("If everyone can read it", "auto", "Always", string(SharingShared), "Never", string(SharingIsolated)),
					}),
				sub("say", "Have it write someone a direct message in its own words (admins)",
					&discord.UserOption{OptionName: "user", Description: "Who gets the message. You can paste a user ID.", Required: true},
					&discord.StringOption{OptionName: "instruction", Description: "What to write, like: go say hi and introduce yourself", Required: true, MaxLength: option.NewInt(maxSayLength)}),
				sub("usage", "Show requests, tokens and costs (admins)"),
				sub("reset", "Delete all settings, messages and memories of this server (admins)",
					&discord.BooleanOption{OptionName: "confirm", Description: "This can't be undone", Required: true}),
				sub("personality", "Show the personality and load changes to its file (admins)"),
				sub("clearcontext", "Forget the conversation in this channel (admins)"),
				sub("model", "Show or change the model (admins)",
					&discord.StringOption{OptionName: "name", Description: "The model to use", Choices: models}),
				sub("remember", "Ask the chatbot to remember something",
					&discord.StringOption{OptionName: "text", Description: "What to remember", Required: true, MaxLength: option.NewInt(maxMemoryLength)},
					about),
				sub("memories", "Show what the chatbot remembers",
					about,
					&discord.IntegerOption{OptionName: "page", Description: "The page to show", Min: option.NewInt(1)},
					&discord.StringOption{
						OptionName:  "privacy",
						Description: "Choose if it can remember you. Opting out deletes what it knows.",
						Choices:     choices("Opt out", "out", "Opt in", "in"),
					}),
				sub("forget", "Delete memories",
					&discord.StringOption{OptionName: "memory", Description: "The ID from /ai memories, or \"all\"", Required: true},
					about),
			},
		},
	}}
}

// userError is shown to who used the command.
type userError string

func (e userError) Error() string { return string(e) }

type command struct {
	plugin.Context
	event   *gateway.InteractionCreateEvent
	options discord.CommandInteractionOptions
	userID  discord.UserID
	admin   bool
}

func (c *command) text(name string) string {
	return c.options.Find(name).String()
}

func (c *command) number(name string) (int, bool) {
	o := c.options.Find(name)
	v, err := o.IntValue()
	return int(v), o.Name != "" && err == nil
}

func (c *command) flag(name string) (value, ok bool) {
	o := c.options.Find(name)
	v, err := o.BoolValue()
	return v, o.Name != "" && err == nil
}

func (c *command) channel() (discord.ChannelID, bool) {
	o := c.options.Find("channel")
	v, err := o.SnowflakeValue()
	return discord.ChannelID(v), o.Name != "" && err == nil && v.IsValid()
}

// adminCommands need the Manage Server permission. The others only touch what
// belongs to the member, unless they check for more.
var adminCommands = map[string]func(*instance, *command) (string, error){
	"enable":       (*instance).cmdEnable,
	"disable":      (*instance).cmdDisable,
	"status":       (*instance).cmdStatus,
	"settings":     (*instance).cmdSettings,
	"say":          (*instance).cmdSay,
	"usage":        (*instance).cmdUsage,
	"reset":        (*instance).cmdReset,
	"personality":  (*instance).cmdPersonality,
	"clearcontext": (*instance).cmdClearContext,
	"model":        (*instance).cmdModel,
}

var memberCommands = map[string]func(*instance, *command) (string, error){
	"remember": (*instance).cmdRemember,
	"memories": (*instance).cmdMemories,
	"forget":   (*instance).cmdForget,
}

func (i *instance) HandleCommand(c plugin.Context, event *gateway.InteractionCreateEvent) error {
	data, ok := event.Data.(*discord.CommandInteraction)
	if !ok || data.Name != "ai" || len(data.Options) == 0 {
		return nil
	}
	var answer func(string) error
	if data.Options[0].Name == "say" {
		var err error
		if answer, err = answerLater(c, event); err != nil {
			return err
		}
	}
	text, err := i.runCommand(c, event, data.Options[0])
	var userErr userError
	if errors.As(err, &userErr) {
		text, err = userErr.Error(), nil
	} else if err != nil {
		text = "Something went wrong, please try again."
	}
	if r := []rune(text); len(r) > maxMessageLength {
		text = string(r[:maxMessageLength-1]) + "…"
	}

	if answer != nil {
		return errors.Join(err, answer(text))
	}
	_, respondErr := c.Discord().CreateInteractionResponse(c, event.ID, event.Token, api.InteractionResponse{
		Type: api.MessageInteractionWithSource,
		Data: &api.InteractionResponseData{
			Content:         option.NewNullableString(text),
			AllowedMentions: &api.AllowedMentions{Parse: []api.AllowedMentionType{}},
			Flags:           discord.EphemeralMessage,
		},
	})
	return errors.Join(err, respondErr)
}

func (i *instance) runCommand(c plugin.Context, event *gateway.InteractionCreateEvent, sub discord.CommandInteractionOption) (string, error) {
	if !event.GuildID.IsValid() && event.User != nil && i.reads(0) {
		// Also for people who left the server, so they can delete their data.
		if run, ok := memberCommands[sub.Name]; ok {
			return run(i, &command{Context: c, event: event, options: sub.Options, userID: event.User.ID})
		}
	}
	if event.Member == nil || !event.GuildID.IsValid() {
		return "", userError("This only works in a server.")
	}
	if !i.allowed(event.GuildID) {
		return "", userError("The chatbot isn't set up for this server. Its host has to add the server's ID to the config.")
	}
	admin, err := isAdmin(c, event.GuildID, event.Member)
	if err != nil {
		return "", fmt.Errorf("failed to check permissions: %w", err)
	}
	cmd := &command{
		Context: c,
		event:   event,
		options: sub.Options,
		userID:  event.Member.User.ID,
		admin:   admin,
	}
	if run, ok := adminCommands[sub.Name]; ok {
		if !cmd.admin {
			return "", userError("You need the Manage Server permission to do that.")
		}
		slog.Info("Chatbot admin command", slog.String("app_id", i.appID), slog.String("guild_id", event.GuildID.String()),
			slog.String("user_id", cmd.userID.String()), slog.String("command", sub.Name))
		return run(i, cmd)
	}
	if run, ok := memberCommands[sub.Name]; ok {
		return run(i, cmd)
	}
	return "", userError("I don't know that command.")
}

// isAdmin is whether the member owns the server or has a role with the Manage
// Server or Administrator permission.
func isAdmin(c plugin.Context, guildID discord.GuildID, member *discord.Member) (bool, error) {
	roles, err := c.Discord().GuildRoles(c, guildID)
	if err != nil {
		return false, err
	}
	const manage = discord.PermissionManageGuild | discord.PermissionAdministrator
	for _, r := range roles {
		has := r.ID == discord.RoleID(guildID) || slices.Contains(member.RoleIDs, r.ID)
		if has && r.Permissions&manage != 0 {
			return true, nil
		}
	}
	guild, err := c.Discord().Guild(c, guildID)
	if err != nil {
		return false, err
	}
	return guild != nil && guild.OwnerID == member.User.ID, nil
}

func (i *instance) changeGuild(c *command, change func(*GuildSettings)) error {
	settings, err := i.p.store.ChatbotGuild(c, i.appID, c.event.GuildID)
	if err != nil {
		return err
	}
	change(&settings)
	return i.p.store.SetChatbotGuild(c, i.appID, c.event.GuildID, settings)
}

func (i *instance) changeChannel(c *command, channelID discord.ChannelID, change func(*ChannelSettings)) error {
	channel, err := i.p.store.ChatbotChannel(c, i.appID, c.event.GuildID, channelID)
	if err != nil {
		return err
	}
	change(&channel.Settings)
	return i.p.store.SetChatbotChannelSettings(c, i.appID, c.event.GuildID, channelID, channel.Settings)
}

func (i *instance) cmdEnable(c *command) (string, error) {
	channelID, hasChannel := c.channel()
	mode := ChannelModeAll
	if c.text("mode") == "mentions" {
		mode = ChannelModeMentions
	}
	if !hasChannel && c.text("mode") == "all" {
		return "", userError("Pick a channel too. It can't answer every message of the whole server.")
	}
	if err := i.changeGuild(c, func(s *GuildSettings) { s.Enabled = true }); err != nil {
		return "", err
	}

	text := "The chatbot is on. It answers mentions and replies."
	if hasChannel {
		if err := i.changeChannel(c, channelID, func(s *ChannelSettings) { s.Mode = mode }); err != nil {
			return "", err
		}
		text = fmt.Sprintf("The chatbot is on, and answers %s in %s.", describeMode(mode), channelID.Mention())
	}
	if problem := i.problem(c); problem != "" {
		text += "\nIt can't answer yet: " + problem + "."
	}
	return text, nil
}

func describeMode(mode ChannelMode) string {
	switch mode {
	case ChannelModeAll:
		return "every message"
	case ChannelModeOff:
		return "nothing"
	}
	return "mentions and replies"
}

func (i *instance) cmdDisable(c *command) (string, error) {
	if channelID, ok := c.channel(); ok {
		if err := i.changeChannel(c, channelID, func(s *ChannelSettings) { s.Mode = ChannelModeOff }); err != nil {
			return "", err
		}
		i.dropRequests(func(m Message) bool { return m.ChannelID == channelID })
		return fmt.Sprintf("The chatbot is off in %s.", channelID.Mention()), nil
	}
	if err := i.changeGuild(c, func(s *GuildSettings) { s.Enabled = false }); err != nil {
		return "", err
	}
	i.dropRequests(func(m Message) bool { return m.GuildID == c.event.GuildID })
	return "The chatbot is off. Its settings and memories are kept, use `/ai reset` to delete them.", nil
}

// problem is why the server's model can't be used, if it can't.
func (i *instance) problem(c *command) string {
	settings, err := i.p.store.ChatbotGuild(c, i.appID, c.event.GuildID)
	if err != nil {
		return "its settings can't be loaded"
	}
	return i.p.models[i.p.modelName(settings)].problem
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

func (i *instance) cmdStatus(c *command) (string, error) {
	settings, err := i.p.store.ChatbotGuild(c, i.appID, c.event.GuildID)
	if err != nil {
		return "", err
	}
	channels, err := i.p.store.ChatbotChannels(c, i.appID, c.event.GuildID)
	if err != nil {
		return "", err
	}

	name := i.p.modelName(settings)
	lines := []string{
		"**Chatbot:** " + onOff(settings.Enabled),
		"**Model:** " + name,
		"**Live requests:** " + onOff(i.p.cfg.LiveRequests),
		"**Direct messages:** " + onOff(i.p.cfg.DirectMessages),
	}
	state, err := i.p.store.ChatbotState(c, i.appID, c.event.GuildID)
	if err != nil {
		return "", err
	}
	rest, err := i.p.rest(c)
	if err != nil {
		return "", err
	}
	if rest.asleep {
		lines = append(lines, fmt.Sprintf("**Asleep:** until <t:%d:f>", rest.wakeAt.Unix()))
	}
	if i.p.cfg.Sleep.Enabled {
		lines = append(lines, fmt.Sprintf("**Energy left:** %d%%", int(100*max(0, 1-rest.used))))
	}
	feels := map[string]string{"glowing": "very happy", "happy": "happy", "down": "a bit down", "hurt": "hurt"}
	lines = append(lines,
		"**Mood:** "+cmp.Or(feels[moodName(state.moodNow(i.p.now()))], "calm"),
		fmt.Sprintf("**Wrote by itself today:** %d of %d", i.p.initiativesToday(state), i.p.initiativeLimit(settings)))
	if problem := i.p.models[name].problem; problem != "" {
		lines = append(lines, "**Can't answer:** "+problem)
	}
	if _, err := i.p.personality.get(); err != nil {
		lines = append(lines, "**Personality file:** it has an error, see `/ai personality`")
	}

	i.mu.Lock()
	waiting := 0
	for _, q := range i.queues {
		for _, b := range q.batches {
			for _, r := range b.requests {
				if r.msg.GuildID == c.event.GuildID {
					waiting++
				}
			}
		}
	}
	problem, at := i.lastProblem, i.lastProblemAt
	i.mu.Unlock()
	lines = append(lines, fmt.Sprintf("**Messages waiting for an answer:** %d", waiting))
	if problem != "" {
		lines = append(lines, fmt.Sprintf("**Last problem:** %s (<t:%d:R>)", problem, at.Unix()))
	}
	for _, ch := range channels {
		if ch.Settings == (ChannelSettings{}) {
			continue
		}
		lines = append(lines, "- "+describeChannel(ch))
	}
	return strings.Join(lines, "\n"), nil
}

func describeChannel(ch Channel) string {
	s := fmt.Sprintf("%s: answers %s", ch.ID.Mention(), describeMode(ch.Settings.Mode))
	if ch.Settings.SpontaneousPercent > 0 {
		s += fmt.Sprintf(", joins in %d%% of the time", ch.Settings.SpontaneousPercent)
	}
	switch ch.Settings.Sharing {
	case SharingShared:
		s += ", its memories can come up everywhere"
	case SharingIsolated:
		s += ", its memories stay there"
	}
	return s
}

func (i *instance) cmdSettings(c *command) (string, error) {
	cooldown, hasCooldown := c.number("cooldown")
	learn, hasLearn := c.flag("learn")
	initiative, hasInitiative := c.number("initiative")
	kaomojis := c.text("kaomojis")
	spontaneous, hasSpontaneous := c.number("spontaneous")
	sharing := c.text("memories")
	channelID, ok := c.channel()
	if !ok {
		channelID = c.event.ChannelID
	}

	// Discord checks these too, but only for its own clients.
	if hasCooldown && (cooldown < 0 || cooldown > 3600) || hasInitiative && (initiative < 0 || initiative > maxInitiatives) || hasSpontaneous && (spontaneous < 0 || spontaneous > 100) ||
		!slices.Contains([]string{"", KaomojisAlways, KaomojisSometimes, KaomojisModel}, kaomojis) ||
		!slices.Contains([]string{"", "auto", string(SharingShared), string(SharingIsolated)}, sharing) {
		return "", userError("One of the values isn't allowed.")
	}
	if sharing == string(SharingShared) && channelID != c.event.ChannelID {
		// Not everyone who manages the server can read every channel.
		return "", userError("Use this in the channel itself to share its memories with the whole server.")
	}

	if hasCooldown || hasLearn || hasInitiative || kaomojis != "" {
		err := i.changeGuild(c, func(s *GuildSettings) {
			if hasCooldown {
				s.CooldownSeconds = &cooldown
			}
			if hasLearn {
				s.Learn = &learn
			}
			if hasInitiative {
				s.Initiative = &initiative
			}
			s.Kaomojis = cmp.Or(kaomojis, s.Kaomojis)
		})
		if err != nil {
			return "", err
		}
	}
	if hasSpontaneous || sharing != "" {
		err := i.changeChannel(c, channelID, func(s *ChannelSettings) {
			if hasSpontaneous {
				s.SpontaneousPercent = spontaneous
			}
			switch sharing {
			case "":
			case "auto":
				s.Sharing = SharingAuto
			default:
				s.Sharing = SharingMode(sharing)
			}
		})
		if err != nil {
			return "", err
		}
	}

	settings, err := i.p.store.ChatbotGuild(c, i.appID, c.event.GuildID)
	if err != nil {
		return "", err
	}
	channel, err := i.p.store.ChatbotChannel(c, i.appID, c.event.GuildID, channelID)
	if err != nil {
		return "", err
	}
	channel.ID = channelID
	wait := i.p.cfg.Behavior.UserCooldown
	if settings.CooldownSeconds != nil {
		wait = time.Duration(*settings.CooldownSeconds) * time.Second
	}
	return strings.Join([]string{
		"**Cooldown:** " + wait.String(),
		"**Remember facts from conversations:** " + onOff(i.learns(settings)),
		fmt.Sprintf("**Messages it may write by itself:** %d a day", i.p.initiativeLimit(settings)),
		"**Kaomojis:** " + cmp.Or(settings.Kaomojis, KaomojisAlways),
		describeChannel(channel),
	}, "\n"), nil
}

func (i *instance) cmdUsage(c *command) (string, error) {
	var lines []string
	periods := i.p.limitPeriods(i.p.now())
	for _, period := range periods {
		here, err := i.p.store.ChatbotUsage(c, i.appID, c.event.GuildID, period.since)
		if err != nil {
			return "", err
		}
		all, err := i.p.store.ChatbotUsage(c, "", 0, period.since)
		if err != nil {
			return "", err
		}
		limit := func(set bool, format string, v any) string {
			if !set {
				return "no limit"
			}
			return fmt.Sprintf(format, v)
		}
		lines = append(lines,
			map[string]string{"daily": "**Today**", "monthly": "**This month**"}[period.name],
			fmt.Sprintf("- Requests: %d, %d of them failed", here.Requests, here.Failed),
			fmt.Sprintf("- Tokens: %d in, %d out", here.InputTokens, here.OutputTokens),
			fmt.Sprintf("- Estimated cost: $%.4f", here.CostUSD),
			fmt.Sprintf("- Average time to answer: %.1fs", here.AvgLatency.Seconds()),
			fmt.Sprintf("- Limits, for all servers together: %d requests (%s), %d tokens (%s), $%.4f (%s)",
				all.Requests, limit(period.requests > 0, "of %d", period.requests),
				all.InputTokens+all.OutputTokens, limit(period.tokens > 0, "of %d", period.tokens),
				all.CostUSD, limit(period.cost > 0, "of $%.2f", period.cost)))
	}
	return strings.Join(append(lines, fmt.Sprintf("The next day starts <t:%d:t>.", periods[0].until.Unix())), "\n"), nil
}

func (i *instance) cmdReset(c *command) (string, error) {
	if confirmed, _ := c.flag("confirm"); !confirmed {
		return "", userError("Nothing was deleted. Set `confirm` to True to delete all settings, messages and memories of this server.")
	}
	i.dropRequests(func(m Message) bool { return m.GuildID == c.event.GuildID })
	if err := i.p.store.ResetChatbotGuild(c, i.appID, c.event.GuildID); err != nil {
		return "", err
	}
	return "All settings, messages and memories of this server are deleted, and the chatbot is off. Its usage is kept, so limits still count.", nil
}

func (i *instance) cmdPersonality(c *command) (string, error) {
	p, err := i.p.personality.get()
	source := "the built-in one"
	if i.p.cfg.PersonalityFile != "" {
		source = "from the host's file"
	}
	n := 0
	for _, list := range p.Kaomojis {
		n += len(list)
	}
	text := fmt.Sprintf("**Name:** %s\n**Personality:** %s, about %d tokens\n**Kaomojis:** %d in %d moods",
		p.Name, source, estimateTokens(p.Prompt), n, len(p.Kaomojis))
	if room := i.p.cfg.Context.System - estimateTokens(fmt.Sprintf(rules, p.Name)) - 2; estimateTokens(p.Prompt) > room {
		text += fmt.Sprintf("\n**Too long:** only the first %d tokens are used.", room)
	}
	if err != nil {
		text += "\n**The file has an error, so the last version that worked is used:** " + err.Error()
	}
	return text + "\nIt can only be changed by editing the file. Changes apply with the next message.", nil
}

func (i *instance) cmdClearContext(c *command) (string, error) {
	channelID := c.event.ChannelID
	i.dropRequests(func(m Message) bool { return m.ChannelID == channelID })
	if err := i.p.store.ClearChatbotChannel(c, i.appID, c.event.GuildID, channelID, discord.MessageID(c.event.ID)); err != nil {
		return "", err
	}
	return "The conversation in this channel is forgotten. Memories are kept, see `/ai memories`.", nil
}

func (i *instance) cmdModel(c *command) (string, error) {
	if name := c.text("name"); name != "" {
		// Only models from the config, so nobody can point it somewhere else.
		if _, ok := i.p.models[name]; !ok {
			return "", userError("There's no model with that name.")
		}
		if err := i.changeGuild(c, func(s *GuildSettings) { s.Model = name }); err != nil {
			return "", err
		}
	}
	settings, err := i.p.store.ChatbotGuild(c, i.appID, c.event.GuildID)
	if err != nil {
		return "", err
	}
	current := i.p.modelName(settings)
	var lines []string
	for _, name := range slices.Sorted(maps.Keys(i.p.models)) {
		m := i.p.models[name]
		s := "- " + name
		if name == current {
			s = "- **" + name + "** (in use)"
		}
		if m.problem != "" {
			s += ": not ready, " + m.problem
		}
		lines = append(lines, s)
	}
	return strings.Join(lines, "\n"), nil
}

// memoryOwner is who the command is about, zero for the server. Nobody can
// name another member.
func (c *command) memoryOwner() discord.UserID {
	if c.text("about") == "server" {
		return 0
	}
	return c.userID
}

func (i *instance) cmdRemember(c *command) (string, error) {
	owner := c.memoryOwner()
	if !owner.IsValid() && !c.admin {
		return "", userError("You need the Manage Server permission to add memories about the server.")
	}
	raw := c.text("text")
	content := cleanMemory(raw)
	if content == "" {
		return "", userError("There's nothing to remember in that.")
	}
	if hasContactOrSecret(raw) {
		return "", userError("That looks like contact details, a password or an address. I don't keep those.")
	}
	if owner.IsValid() {
		out, err := i.p.store.ChatbotOptedOut(c, i.appID, owner)
		if err != nil {
			return "", err
		}
		if out {
			return "", userError("You opted out of being remembered. Use `/ai memories privacy:Opt in` first.")
		}
	}

	m := Memory{
		GuildID:    c.event.GuildID,
		UserID:     owner,
		Content:    content,
		Explicit:   true,
		Confidence: 1,
		Relevance:  0.8,
		CreatedAt:  i.p.now(),
		UpdatedAt:  i.p.now(),
	}
	where := ""
	if !i.shares(c, c, c.event.GuildID, c.event.ChannelID) {
		m.ChannelID = c.event.ChannelID
		where = " It only comes up in this channel, as not everyone can read it."
	}
	if err := i.p.remember(c, i.appID, m); errors.Is(err, errMemoryFull) {
		return "", userError("There's no room for more. Delete something with `/ai forget` first.")
	} else if err != nil {
		return "", err
	}
	return "Got it, I'll remember that." + where, nil
}

// visibleMemories are the memories the member can know about here: all of
// their own, and the server's that aren't from a channel they may not see. Ones
// that ran out are as good as deleted.
func (i *instance) visibleMemories(c *command, owner discord.UserID) ([]Memory, error) {
	list, err := i.p.store.ChatbotMemories(c, i.appID, c.event.GuildID, owner)
	now := i.p.now()
	list = slices.DeleteFunc(list, func(m Memory) bool { return m.expired(now) })
	if err != nil || owner.IsValid() {
		return list, err
	}
	visible := i.visibility(c, c, c.event.GuildID, c.event.ChannelID)
	return slices.DeleteFunc(list, func(m Memory) bool { return !visible(m.ChannelID) }), nil
}

func (i *instance) cmdMemories(c *command) (string, error) {
	switch c.text("privacy") {
	case "out":
		// First, so nothing new is saved while the rest is deleted.
		if err := i.p.store.SetChatbotOptedOut(c, i.appID, c.userID, true); err != nil {
			return "", err
		}
		i.dropRequests(func(m Message) bool { return m.AuthorID == c.userID })
		if err := i.deleteUser(c); err != nil {
			return "", err
		}
		return "You opted out, and what I knew about you is deleted. I'll still answer when you mention me, but your messages aren't kept.", nil
	case "in":
		if err := i.p.store.SetChatbotOptedOut(c, i.appID, c.userID, false); err != nil {
			return "", err
		}
		return "You opted in. I can remember you again.", nil
	}

	owner := c.memoryOwner()
	if !owner.IsValid() && i.p.cfg.mamaID().IsValid() && !i.p.cfg.isMama(c.userID) {
		return "", userError("Only Mama can see everything I remember about the server. You can always see what I remember about you.")
	}
	list, err := i.visibleMemories(c, owner)
	if err != nil {
		return "", err
	}
	title := "What I remember about you"
	if !owner.IsValid() {
		title = "What I remember about the server"
	}
	extra, err := i.describeNotes(c, owner)
	if err != nil {
		return "", err
	}
	if len(list) == 0 && len(extra) > 0 {
		return strings.Join(append([]string{"**" + title + "**"}, append(extra, "Use `/ai forget` with an ID to delete one.")...), "\n"), nil
	}
	if len(list) == 0 {
		if owner.IsValid() {
			if out, err := i.p.store.ChatbotOptedOut(c, i.appID, owner); err == nil && out {
				return "You opted out, so I don't remember anything about you.", nil
			}
		}
		return title + ": nothing yet.", nil
	}

	pages := (len(list) + memoriesPerPage - 1) / memoriesPerPage
	page, _ := c.number("page")
	page = min(max(page, 1), pages)
	lines := []string{fmt.Sprintf("**%s** (page %d of %d)", title, page, pages)}
	if page == 1 {
		lines = append(lines, extra...)
	}
	for _, m := range list[(page-1)*memoriesPerPage : min(page*memoriesPerPage, len(list))] {
		how := "learned"
		if m.Explicit {
			how = "you asked"
			if !owner.IsValid() {
				how = "added by an admin"
			}
		} else if m.Confidence < 0.85 {
			how = "learned, not certain"
		}
		if !m.ExpiresAt.IsZero() {
			how += fmt.Sprintf(", until <t:%d:d>", m.ExpiresAt.Unix())
		}
		lines = append(lines, fmt.Sprintf("`%s` %s (%s)", m.ID, m.Content, how))
	}
	return strings.Join(append(lines, "Use `/ai forget` with an ID to delete one."), "\n"), nil
}

// home is the server the command is about, also in direct messages.
func (i *instance) home(c *command) (discord.GuildID, error) {
	_, home, err := i.settings(c, c, c.event.GuildID, c.userID)
	return home, err
}

const birthdayID = "birthday"

// describeNotes lists the member's birthday, and what they'll be asked about.
func (i *instance) describeNotes(c *command, owner discord.UserID) ([]string, error) {
	if !owner.IsValid() {
		return nil, nil
	}
	home, err := i.home(c)
	if err != nil || !home.IsValid() {
		return nil, err
	}
	var lines []string
	person, err := i.p.store.ChatbotPerson(c, i.appID, home, owner)
	if err != nil {
		return nil, err
	}
	if person != nil && person.Birthday.known() {
		lines = append(lines, fmt.Sprintf("`%s` Your birthday is on %d %s", birthdayID, person.Birthday.Day, person.Birthday.Month))
	}
	plans, err := i.p.store.ChatbotPlans(c, i.appID, home, owner)
	for _, p := range plans {
		lines = append(lines, fmt.Sprintf("`%s` I want to ask you: %s (<t:%d:D>)", p.ID, p.About, p.DueAt.Unix()))
	}
	return lines, err
}

// forgetNote deletes the birthday or a plan with the ID, if there's one.
func (i *instance) forgetNote(c *command, owner discord.UserID, id string) (bool, error) {
	home, err := i.home(c)
	if err != nil || !home.IsValid() || !owner.IsValid() {
		return false, err
	}
	if id == birthdayID {
		person, err := i.p.store.ChatbotPerson(c, i.appID, home, owner)
		if err != nil || person == nil || !person.Birthday.known() {
			return false, err
		}
		return true, i.changePerson(c, home, owner, func(p *Person) { p.Birthday = Birthday{} })
	}
	plans, err := i.p.store.ChatbotPlans(c, i.appID, home, owner)
	if err != nil || !slices.ContainsFunc(plans, func(p Plan) bool { return p.ID == id }) {
		return false, err
	}
	return true, i.p.store.DeleteChatbotPlan(c, i.appID, id)
}

func (i *instance) cmdForget(c *command) (string, error) {
	owner := c.memoryOwner()
	if !owner.IsValid() && !c.admin {
		return "", userError("You need the Manage Server permission to delete memories about the server.")
	}
	id := strings.ToLower(strings.Trim(strings.TrimSpace(c.text("memory")), "`"))

	if id == "all" && owner.IsValid() {
		i.dropRequests(func(m Message) bool { return m.AuthorID == c.userID })
		if err := i.deleteUser(c); err != nil {
			return "", err
		}
		return "Everything I knew about you is deleted, your messages included. To stay forgotten, use `/ai memories privacy:Opt out`.", nil
	}

	if id != "all" {
		if found, err := i.forgetNote(c, owner, id); err != nil {
			return "", err
		} else if found {
			return "Forgotten.", nil
		}
	}

	var remove []Memory
	if id == "all" {
		list, err := i.p.store.ChatbotMemories(c, i.appID, c.event.GuildID, owner)
		if err != nil {
			return "", err
		}
		remove = list
	} else {
		list, err := i.visibleMemories(c, owner)
		if err != nil {
			return "", err
		}
		for _, m := range list {
			if m.ID == id {
				remove = append(remove, m)
			}
		}
		if len(remove) == 0 {
			return "", userError("There's no memory with that ID. `/ai memories` shows them.")
		}
	}
	for _, m := range remove {
		if err := i.p.store.DeleteChatbotMemory(c, i.appID, c.event.GuildID, owner, m.ID); err != nil {
			return "", err
		}
	}
	if id == "all" {
		return fmt.Sprintf("%d memories about the server are deleted.", len(remove)), nil
	}
	return "Forgotten.", nil
}

// deleteUser waits for changes to what's known about them, or one could save it
// again.
func (i *instance) deleteUser(c *command) error {
	i.lifeMu.Lock()
	defer i.lifeMu.Unlock()
	return i.p.store.DeleteChatbotUserData(c, i.appID, c.userID)
}
