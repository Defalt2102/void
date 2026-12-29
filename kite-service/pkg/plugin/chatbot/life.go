package chatbot

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/diamondburned/arikawa/v3/discord"
)

const (
	// Half of a mood is gone after this long.
	moodHalfLife = 3 * time.Hour
	kindMood     = 0.35
	rudeMood     = -0.4
	// Someone who's gone for this long is missed.
	missedAfter = 5 * 24 * time.Hour
	// How fast it reads and types, and the longest it takes for a message.
	typingSpeed   = 22 // characters a second
	thinkingTime  = 1200 * time.Millisecond
	maxTypingTime = 9 * time.Second
	// The chance to send two messages instead of one, in percent.
	splitChance = 35
	minSplit    = 70
	maxPlans    = 5
	planHorizon = 90 * 24 * time.Hour
)

// The keys of a personality's times, moods and bonds, see nuggette.toml.
var (
	timeNames = []string{"night", "early", "morning", "afternoon", "evening", "late"}
	moodNames = []string{"glowing", "happy", "down", "hurt"}
	bondNames = []string{"new", "familiar", "friend", "close"}
)

func timeName(hour int) string {
	switch {
	case hour < 5:
		return "night"
	case hour < 9:
		return "early"
	case hour < 12:
		return "morning"
	case hour < 17:
		return "afternoon"
	case hour < 21:
		return "evening"
	}
	return "late"
}

// moodNow is what's left of the mood. It fades, so nothing is held against
// anyone for long.
func (s GuildState) moodNow(now time.Time) float64 {
	age := max(0, now.Sub(s.MoodAt))
	return s.Mood * math.Pow(0.5, age.Hours()/moodHalfLife.Hours())
}

func (s *GuildState) addMood(change float64, now time.Time) {
	s.Mood = max(-1, min(1, s.moodNow(now)+change))
	s.MoodAt = now
}

func moodName(mood float64) string {
	switch {
	case mood >= 0.6:
		return "glowing"
	case mood >= 0.2:
		return "happy"
	case mood <= -0.6:
		return "hurt"
	case mood <= -0.2:
		return "down"
	}
	return ""
}

// rudePattern is only used for messages to the chatbot.
var rudePattern = regexp.MustCompile(`(?i)\b(shut up|stfu|hate (you|u)|(you'?re|u r|ur|you are|so|such an?) (\w+ )?(stupid|dumb|useless|annoying|ugly|trash|idiot|worst)|stupid (bot|maid)|bad (bot|maid|girl)|fuck (you|off)|halt('s| die| dein)? (maul|klappe|fresse)|hasse dich|(du )?(bist|nervst)( so| echt| voll)? (dumm|blöd|nutzlos|hässlich|nervig)|du nervst|dumme[rs]? (bot|maid))\b`)

func isRude(content string) bool { return rudePattern.MatchString(content) }

// bondName is how close they are. It takes both talking and time.
func bondName(p *Person) string {
	if p == nil {
		return "new"
	}
	switch score := p.Replies + 5*p.Days; {
	case score >= 200 && p.Days >= 10:
		return "close"
	case score >= 60 && p.Days >= 3:
		return "friend"
	case score >= 15:
		return "familiar"
	}
	return "new"
}

// lifeNote tells the model what time it is, how the character feels, and how
// well it knows the author.
func (p *Personality) lifeNote(now time.Time, state GuildState, person *Person, mama bool, author string) string {
	lines := []string{fmt.Sprintf("- It's %s where you live. %s", now.Format("Monday, 2 January 2006, 15:04"), p.Times[timeName(now.Hour())])}
	if s := p.Moods[moodName(state.moodNow(now))]; s != "" {
		lines = append(lines, "- "+s)
	}
	if author != "" {
		bond := bondName(person)
		if mama {
			bond = "close"
		}
		if s := p.Bonds[bond]; s != "" {
			lines = append(lines, "- "+strings.ReplaceAll(s, "{name}", author))
		}
		if person != nil && !person.AwaySince.IsZero() {
			lines = append(lines, fmt.Sprintf("- %s is back after %d days without a word. You missed them, so let them feel it in a sentence. Never make them feel bad about having been gone.",
				author, max(1, int(person.LastSeen.Sub(person.AwaySince).Hours()/24))))
		}
		if person != nil && person.Birthday.on(now) {
			lines = append(lines, fmt.Sprintf("- It's %s's birthday today!", author))
		}
	}
	return "RIGHT NOW (let it color how you sound, don't report it)\n" + strings.Join(lines, "\n")
}

// changeState and changePerson read, change and save. Everything that does
// goes through them, so changes at the same time don't undo each other.
func (i *instance) changeState(ctx context.Context, guildID discord.GuildID, change func(*GuildState)) error {
	i.lifeMu.Lock()
	defer i.lifeMu.Unlock()
	state, err := i.p.store.ChatbotState(ctx, i.appID, guildID)
	if err != nil {
		return err
	}
	change(&state)
	return i.p.store.SetChatbotState(ctx, i.appID, guildID, state)
}

func (i *instance) changePerson(ctx context.Context, guildID discord.GuildID, userID discord.UserID, change func(*Person)) error {
	i.lifeMu.Lock()
	defer i.lifeMu.Unlock()
	person, err := i.p.store.ChatbotPerson(ctx, i.appID, guildID, userID)
	if err != nil {
		return err
	}
	if person == nil {
		person = &Person{GuildID: guildID, UserID: userID}
	}
	change(person)
	return i.p.store.SaveChatbotPerson(ctx, i.appID, *person)
}

// meet notes that someone wrote, and returns whether they were missed.
func (i *instance) meet(ctx context.Context, home discord.GuildID, msg Message) (missed bool, err error) {
	now := i.p.now()
	err = i.changePerson(ctx, home, msg.AuthorID, func(p *Person) {
		if !p.LastSeen.IsZero() && now.Sub(p.LastSeen) >= missedAfter {
			p.AwaySince = p.LastSeen
			missed = bondName(p) != "new"
		}
		if p.LastSeen.IsZero() || i.p.local(p.LastSeen).Format(time.DateOnly) != i.p.local(now).Format(time.DateOnly) {
			p.Days++
			if now.Sub(p.LastSeen) < missedAfter {
				// They've been back since yesterday, so it's no news anymore.
				p.AwaySince = time.Time{}
			}
		}
		p.Name, p.LastSeen = msg.AuthorName, now
	})
	return missed, err
}

// feel changes the mood after a message to the chatbot.
func (i *instance) feel(ctx context.Context, home discord.GuildID, content string) error {
	change := 0.0
	switch {
	case isRude(content):
		change = rudeMood
	case isKind(content):
		change = kindMood
	default:
		return nil
	}
	return i.changeState(ctx, home, func(s *GuildState) { s.addMood(change, i.p.now()) })
}

// local is the time where the character lives.
func (p *Plugin) local(t time.Time) time.Time { return t.In(p.location) }

func (b Birthday) known() bool { return b.Month > 0 }

// on is whether it's the day of the birthday. The ones on 29 February are on
// the 28th in other years.
func (b Birthday) on(day time.Time) bool {
	if !b.known() {
		return false
	}
	date := b.in(day.Year(), day.Location())
	return date.Month() == day.Month() && date.Day() == day.Day()
}

func (b Birthday) in(year int, loc *time.Location) time.Time {
	date := time.Date(year, b.Month, b.Day, 0, 0, 0, 0, loc)
	if date.Month() != b.Month {
		date = date.AddDate(0, 0, -1)
	}
	return date
}

var birthdayWords = regexp.MustCompile(`(?i)\b(birth ?day\w*|b-?day|geburtstag\w*|born|geboren)\b`)

// parseBirthday reads a month and day the model found in a message, which has
// to be about a birthday, so it can't be made up.
func parseBirthday(value, message string) (Birthday, bool) {
	month, day, ok := strings.Cut(strings.TrimSpace(value), "-")
	m, err1 := strconv.Atoi(month)
	d, err2 := strconv.Atoi(day)
	// A leap year, as people are born on 29 February too.
	date := time.Date(2024, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	if !ok || err1 != nil || err2 != nil || int(date.Month()) != m || date.Day() != d || !birthdayWords.MatchString(message) {
		return Birthday{}, false
	}
	return Birthday{Month: time.Month(m), Day: d}, true
}

// note is something the model wants to keep from a message: a birthday, or
// something to ask about.
type note struct {
	msg      Message
	birthday string
	when     string
	about    string
}

// keepNote checks what the model found and saves it. It's only ever about the
// author of the message.
func (i *instance) keepNote(ctx context.Context, home discord.GuildID, n note) error {
	if out, err := i.p.store.ChatbotOptedOut(ctx, i.appID, n.msg.AuthorID); err != nil || out || n.msg.FromSelf {
		return err
	}
	dm := !n.msg.GuildID.IsValid()

	if b, ok := parseBirthday(n.birthday, n.msg.Content); ok {
		b.ChannelID, b.DM, b.MessageID = n.msg.ChannelID, dm, n.msg.ID
		return i.changePerson(ctx, home, n.msg.AuthorID, func(p *Person) {
			if p.Birthday.Month == b.Month && p.Birthday.Day == b.Day {
				return
			}
			if today := i.p.local(i.p.now()); b.on(today) {
				// The answer they get already is about it.
				b.WishedYear = today.Year()
			}
			p.Birthday = b
			if p.Name == "" {
				p.Name, p.LastSeen = n.msg.AuthorName, i.p.now()
			}
		})
	}

	about := cleanMemory(n.about)
	due, ok := i.p.askTime(n.when)
	if !ok || about == "" || !learnable(about) {
		return nil
	}
	i.lifeMu.Lock()
	defer i.lifeMu.Unlock()
	plans, err := i.p.store.ChatbotPlans(ctx, i.appID, home, n.msg.AuthorID)
	if err != nil {
		return err
	}
	plan := Plan{
		ID: newMemoryID(), GuildID: home, UserID: n.msg.AuthorID, ChannelID: n.msg.ChannelID,
		DM: dm, MessageID: n.msg.ID, About: about, DueAt: due,
	}
	for _, old := range plans {
		sameDay := i.p.local(old.DueAt).Format(time.DateOnly) == i.p.local(due).Format(time.DateOnly)
		if old.MessageID == plan.MessageID || similar(old.About, about) || (sameDay && overlap(terms(old.About), terms(about)) > 0) {
			plan.ID = old.ID
			return i.p.store.SaveChatbotPlan(ctx, i.appID, plan)
		}
	}
	if len(plans) >= maxPlans {
		return nil
	}
	return i.p.store.SaveChatbotPlan(ctx, i.appID, plan)
}

// askTime is when to ask about something on a day: in the evening, when it's
// over.
func (p *Plugin) askTime(day string) (time.Time, bool) {
	date, err := time.ParseInLocation(time.DateOnly, strings.TrimSpace(day), p.location)
	if err != nil {
		return time.Time{}, false
	}
	now := p.local(p.now())
	if date.Format(time.DateOnly) < now.Format(time.DateOnly) || date.Sub(now) > planHorizon {
		return time.Time{}, false
	}
	due := time.Date(date.Year(), date.Month(), date.Day(), 18, rand.IntN(120), 0, 0, p.location)
	if due.Sub(now) < 3*time.Hour {
		// It's too soon to know, so tomorrow.
		due = time.Date(date.Year(), date.Month(), date.Day()+1, 11, rand.IntN(120), 0, 0, p.location)
	}
	return due, true
}

// markers are what the model adds to a reply for the chatbot, not for people.
var (
	markerPattern   = regexp.MustCompile(`(?i)\[\s*(ask|birthday|skip|react(?:ion)?)\b[^\]\n]*\]`)
	askPattern      = regexp.MustCompile(`(?i)\[\s*ask\s*:\s*(\d{4}-\d{2}-\d{2})\s*\|([^\]\n]+)\]`)
	birthdayPattern = regexp.MustCompile(`(?i)\[\s*birthday\s*:\s*(\d{1,2}-\d{1,2})\s*\]`)
	skipPattern     = regexp.MustCompile(`(?i)\[\s*skip\s*\]`)
)

// cutNotes takes the notes out of an answer. All of them go, also ones that
// are wrong.
func cutNotes(text string, msg Message) (rest string, notes []note) {
	if m := birthdayPattern.FindStringSubmatch(text); m != nil {
		notes = append(notes, note{msg: msg, birthday: m[1]})
	}
	if m := askPattern.FindStringSubmatch(text); m != nil {
		notes = append(notes, note{msg: msg, when: m[1], about: m[2]})
	}
	return strings.TrimSpace(markerPattern.ReplaceAllString(text, "")), notes
}

func (i *instance) keepNotes(ctx context.Context, home discord.GuildID, notes []note) {
	for _, n := range notes {
		if err := i.keepNote(ctx, home, n); err != nil {
			slog.Error("Failed to save what the chatbot wants to come back to", slog.String("app_id", i.appID), slog.String("error", err.Error()))
		}
	}
}

// typingTime is how long someone would take to write a text.
func typingTime(text string) time.Duration {
	return min(maxTypingTime, thinkingTime+time.Duration(utf8.RuneCountInString(text))*time.Second/typingSpeed)
}

// pause waits like someone who's typing. It's shorter if others are waiting.
func (i *instance) pause(ctx context.Context, channelID discord.ChannelID, d time.Duration) {
	if !i.p.cfg.Behavior.HumanTiming || d <= 0 {
		return
	}
	i.mu.Lock()
	if q := i.queues[channelID]; q != nil && len(q.batches) > 0 {
		d /= 4
	}
	i.mu.Unlock()
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

var sentenceEnd = regexp.MustCompile(`[.!?…~]+["*)]?\s+`)

// splitTalk sometimes makes two messages of one, like people do in a chat.
func (p *Personality) splitTalk(text string) []string {
	if len([]rune(text)) < minSplit || strings.Contains(text, "```") || seriousPattern.MatchString(text) || rand.IntN(100) >= splitChance {
		return []string{text}
	}
	return p.splitAtSentence(text)
}

// splitAtSentence splits near the middle, but never in a kaomoji, and leaves
// none alone.
func (p *Personality) splitAtSentence(text string) []string {
	spans := p.kaomojiSpans(text)
	best, bestDistance := 0, len(text)
	try := func(at int) {
		inside := slices.ContainsFunc(spans, func(s [2]int) bool { return at > s[0] && at < s[1] })
		if distance := max(at-len(text)/2, len(text)/2-at); !inside && distance < bestDistance {
			best, bestDistance = at, distance
		}
	}
	for _, m := range sentenceEnd.FindAllStringIndex(text, -1) {
		at := m[1]
		// A kaomoji belongs to the sentence before it.
		for _, s := range spans {
			if s[0] == at {
				at = s[1]
			}
		}
		try(at)
	}
	first, second := strings.TrimSpace(text[:best]), strings.TrimSpace(text[best:])
	if len(terms(first)) == 0 || len(terms(second)) == 0 || strings.Count(first, "*")%2 != 0 || strings.Count(first, "\"")%2 != 0 {
		return []string{text}
	}
	return []string{first, second}
}
