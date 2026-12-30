package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSavePrototypeConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ConfigFile)
	before := "# Keep me\r\n[prototype]\r\nusername = \"old\"\r\npassword_hash = \"a much longer hash than the new one, so the file shrinks\"\r\n\r\n[discord]\r\nclient_id = \"1\" # and me\r\n"
	if err := os.WriteFile(path, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}

	want := PrototypeConfig{Username: `a "quoted" \ name`, PasswordHash: "$2a$12$x"}
	for range 2 {
		if err := SavePrototypeConfig(dir, want); err != nil {
			t.Fatal(err)
		}
	}

	got, err := LoadPrototypeConfig(dir)
	if err != nil || got != want {
		t.Errorf("got %+v, %v, want %+v", got, err, want)
	}
	after, _ := os.ReadFile(path)
	for _, keep := range []string{"# Keep me", "[discord]\r\nclient_id = \"1\" # and me"} {
		if !strings.Contains(string(after), keep) {
			t.Errorf("%q is gone from:\n%s", keep, after)
		}
	}
	if strings.Count(string(after), "[prototype]") != 1 || strings.Contains(string(after), "old") {
		t.Errorf("old login is still in:\n%s", after)
	}
}

func TestSavePrototypeConfigKeepsBrokenFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ConfigFile)
	broken := "[discord\nclient_id = 1\n"
	if err := os.WriteFile(path, []byte(broken), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SavePrototypeConfig(dir, PrototypeConfig{Username: "a", PasswordHash: "b"}); err == nil {
		t.Error("want an error")
	}
	if after, _ := os.ReadFile(path); string(after) != broken {
		t.Errorf("file changed to:\n%s", after)
	}
}
