package chatbot

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/pelletier/go-toml/v2"
)

//go:embed nuggette.toml
var defaultPersonality []byte

// Personality is the character, from a file that can be edited while the
// service runs.
type Personality struct {
	Name string `toml:"name"`
	// Aliases are other names it answers to.
	Aliases  []string            `toml:"aliases"`
	Prompt   string              `toml:"prompt"`
	Lines    PersonalityLines    `toml:"lines"`
	Kaomojis map[string][]string `toml:"kaomojis"`
	// Reactions are emojis for kind messages.
	Reactions []string `toml:"reactions"`
	// Times, Moods and Bonds describe the character at a time of day, in a
	// mood, and with people it knows more or less well. See life.go for the
	// names, all of which can be left out.
	Times map[string]string `toml:"times"`
	Moods map[string]string `toml:"moods"`
	Bonds map[string]string `toml:"bonds"`
	// Tired is how it shows that a limit is nearly used up, or that it's about
	// to go to bed.
	Tired map[string]string `toml:"tired"`
	Sleep PersonalitySleep  `toml:"sleep"`

	called *regexp.Regexp
}

type PersonalityLines struct {
	Error string `toml:"error"`
	Limit string `toml:"limit"`
	// Overwhelmed is sent when many talk to it at once.
	Overwhelmed string `toml:"overwhelmed"`
	// Direct is sent when someone had all direct messages of the day.
	Direct string `toml:"direct"`
}

// PersonalitySleep is what it says while it's asleep, without a model.
type PersonalitySleep struct {
	Talk []string `toml:"talk"`
	// {wake} in EmbedText is when it gets up.
	EmbedTitle string `toml:"embed_title"`
	EmbedText  string `toml:"embed_text"`
	// Serious is for messages of someone who may need help.
	Serious string `toml:"serious"`
}

func parsePersonality(raw []byte) (*Personality, error) {
	var p Personality
	if err := toml.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("failed to parse personality: %w", err)
	}
	if p.Name == "" || p.Prompt == "" {
		return nil, errors.New("a personality needs a name and a prompt")
	}
	p.called = calledPattern(append([]string{p.Name}, p.Aliases...))
	return &p, nil
}

// calledPattern finds the names as whole words, also with the last letter
// drawn out, like Nuggyyy.
func calledPattern(names []string) *regexp.Regexp {
	var list []string
	for _, name := range names {
		if name = strings.TrimSpace(name); name != "" {
			list = append(list, regexp.QuoteMeta(name)+regexp.QuoteMeta(string([]rune(name)[len([]rune(name))-1:]))+"*")
		}
	}
	return regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}_])(?:` + strings.Join(list, "|") + `)(?:$|[^\p{L}\p{N}_])`)
}

var emojiNamePattern = regexp.MustCompile(`:\w+:`)

// isCalled is whether a message has one of the names in it. Links and emojis
// with the name don't count.
func (p *Personality) isCalled(content string) bool {
	content = linkNotePattern.ReplaceAllString(content, " ")
	return p.called.MatchString(emojiNamePattern.ReplaceAllString(content, " "))
}

// personalityLoader reads the file again when it changed.
type personalityLoader struct {
	path string

	mu      sync.Mutex
	current *Personality
	modTime time.Time
	size    int64
	err     error
}

func newPersonalityLoader(path string) *personalityLoader {
	p, err := parsePersonality(defaultPersonality)
	if err != nil {
		// It's part of the binary, and a test parses it.
		panic(err)
	}
	return &personalityLoader{path: path, current: p}
}

// get returns the personality. If the file can't be read, it's the last one
// that could, and the error says why.
func (l *personalityLoader) get() (*Personality, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.path == "" {
		return l.current, nil
	}

	info, err := os.Stat(l.path)
	if err != nil {
		l.err = errors.New("the personality file can't be opened")
		l.modTime = time.Time{}
		return l.current, l.err
	}
	if info.ModTime().Equal(l.modTime) && info.Size() == l.size {
		return l.current, l.err
	}
	l.modTime, l.size = info.ModTime(), info.Size()

	var p *Personality
	raw, err := os.ReadFile(l.path)
	if err == nil {
		p, err = parsePersonality(raw)
	}
	l.err = err
	if err == nil {
		l.current = p
	}
	return l.current, l.err
}
