package chatbot

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/pelletier/go-toml/v2"
)

//go:embed nuggette.toml
var defaultPersonality []byte

// Personality is the character, from a file that can be edited while the
// service runs.
type Personality struct {
	Name     string              `toml:"name"`
	Prompt   string              `toml:"prompt"`
	Lines    PersonalityLines    `toml:"lines"`
	Kaomojis map[string][]string `toml:"kaomojis"`
}

type PersonalityLines struct {
	Error string `toml:"error"`
	Limit string `toml:"limit"`
}

func parsePersonality(raw []byte) (*Personality, error) {
	var p Personality
	if err := toml.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("failed to parse personality: %w", err)
	}
	if p.Name == "" || p.Prompt == "" {
		return nil, errors.New("a personality needs a name and a prompt")
	}
	return &p, nil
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
