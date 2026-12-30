package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/providers/rawbytes"
	"github.com/knadh/koanf/v2"
	gotoml "github.com/pelletier/go-toml/v2"
)

// PrototypeConfig is the login of the website's /prototype page. The page
// stays locked without one. It's set with "admin prototype-login".
type PrototypeConfig struct {
	Username string `toml:"username"`
	// PasswordHash is a bcrypt hash.
	PasswordHash string `toml:"password_hash"`
}

func (c PrototypeConfig) IsSet() bool {
	return c.Username != "" && c.PasswordHash != ""
}

// LoadPrototypeConfig reads only the login, so a new one works without a
// restart, which would stop every bot for a moment.
func LoadPrototypeConfig(basePath string) (PrototypeConfig, error) {
	k, err := loadBase(basePath)
	if err != nil {
		return PrototypeConfig{}, err
	}
	return PrototypeConfig{
		Username:     k.String("prototype.username"),
		PasswordHash: k.String("prototype.password_hash"),
	}, nil
}

// SavePrototypeConfig replaces the login in the config file and keeps the rest
// as it is, with its comments.
func SavePrototypeConfig(basePath string, conf PrototypeConfig) error {
	// The file is mounted into the container by itself, so it has to be changed
	// in place instead of replaced.
	f, err := os.OpenFile(filepath.Join(basePath, ConfigFile), os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("failed to open config file: %w", err)
	}
	defer f.Close()

	old, err := io.ReadAll(f)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}
	updated, err := replacePrototypeSection(old, conf)
	if err != nil {
		return err
	}

	// Truncating last means the file is never empty.
	if _, err := f.WriteAt(updated, 0); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}
	if err := f.Truncate(int64(len(updated))); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}
	return f.Sync()
}

func replacePrototypeSection(old []byte, conf PrototypeConfig) ([]byte, error) {
	section, err := gotoml.Marshal(map[string]PrototypeConfig{"prototype": conf})
	if err != nil {
		return nil, fmt.Errorf("failed to encode login: %w", err)
	}

	var kept strings.Builder
	inSection := false
	for line := range strings.Lines(string(old)) {
		if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, "[") {
			inSection = strings.HasPrefix(trimmed, "[prototype]")
		}
		if !inSection {
			kept.WriteString(line)
		}
	}
	updated := []byte(strings.TrimRight(kept.String(), "\r\n") + "\n\n")
	updated = append(updated, section...)
	updated = bytes.TrimLeft(updated, "\n")

	// The file also has the keys of everything else, so it's only written if
	// it can be read again.
	k := koanf.New(".")
	if err := k.Load(rawbytes.Provider(updated), toml.Parser()); err != nil {
		return nil, fmt.Errorf("the config file isn't valid, so it wasn't changed: %w", err)
	}
	if k.String("prototype.username") != conf.Username || k.String("prototype.password_hash") != conf.PasswordHash {
		return nil, errors.New("the login couldn't be added to the config file, so it wasn't changed")
	}
	return updated, nil
}
