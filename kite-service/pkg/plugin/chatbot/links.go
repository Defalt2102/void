package chatbot

import (
	"net/url"
	"path"
	"regexp"
	"strings"
	"unicode"
)

var (
	linkPattern = regexp.MustCompile(`<?https?://[^\s<>]+>?`)
	// linkNotePattern matches what describeLink returns.
	linkNotePattern = regexp.MustCompile(`\[(?:GIF|picture|video|link) [^\]\n]*\]`)
)

const maxLinkWords = 14

// Words in addresses that say nothing about what's behind them.
var linkFiller = map[string]bool{
	"gif": true, "gifs": true, "view": true, "watch": true, "html": true, "htm": true, "php": true, "aspx": true, "index": true,
	"www": true, "clip": true, "clips": true, "image": true, "images": true, "media": true, "video": true, "videos": true,
}

// describeLink says what a link is about, going by the words in its address,
// like .../gif/cute-dog-wagging-tail. Nothing is opened, as that would let
// anyone make the host send requests. What's after a ? is left out, as it's
// often private.
func describeLink(raw string) string {
	raw = strings.Trim(raw, "<>")
	trimmed := strings.TrimRight(raw, ".,!?;:)'\"")
	end := raw[len(trimmed):]
	u, err := url.Parse(trimmed)
	if err != nil || u.Hostname() == "" {
		return "[link you can't read]" + end
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	lowerPath := strings.ToLower(u.Path)

	kind := "link"
	ext := path.Ext(lowerPath)
	switch {
	case ext == ".gif", strings.Contains(host, "tenor."), strings.Contains(host, "giphy."), strings.Contains(host, "klipy."), strings.Contains(host, "klippy."),
		strings.Contains(lowerPath, "/gif/"), strings.Contains(lowerPath, "/gifs/"):
		kind = "GIF"
	case ext == ".png", ext == ".jpg", ext == ".jpeg", ext == ".webp":
		kind = "picture"
	case ext == ".mp4", ext == ".webm", ext == ".mov", host == "youtube.com", host == "youtu.be":
		kind = "video"
	}

	words := linkWords(strings.TrimSuffix(u.Path, path.Ext(u.Path)))
	if len(words) == 0 {
		return "[" + kind + " from " + host + ", its address doesn't say what it shows]" + end
	}
	return "[" + kind + " from " + host + " showing: " + strings.Join(words, " ") + "]" + end
}

// linkWords returns the words of the part of the path that has the most.
func linkWords(p string) []string {
	var best []string
	for _, segment := range strings.Split(p, "/") {
		var words []string
		seen := make(map[string]bool)
		for _, w := range strings.FieldsFunc(segment, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\'' }) {
			lower := strings.ToLower(w)
			if linkFiller[lower] || seen[lower] || isLinkID(w) {
				continue
			}
			seen[lower] = true
			words = append(words, lower)
		}
		// Later parts are more specific.
		if len(words) >= len(best) && len(words) > 0 {
			best = words
		}
	}
	return best[:min(len(best), maxLinkWords)]
}

// isLinkID tells IDs like 17021366371477003019 or J3jAp from words.
func isLinkID(w string) bool {
	digits, letters, innerUpper := 0, 0, false
	for i, r := range w {
		switch {
		case unicode.IsDigit(r):
			digits++
		default:
			letters++
			if i > 0 && unicode.IsUpper(r) {
				innerUpper = true
			}
		}
	}
	upperOnly := strings.ToUpper(w) == w
	return digits > 4 || (digits > 0 && letters > 2) || (innerUpper && !upperOnly) || len([]rune(w)) > 24
}
