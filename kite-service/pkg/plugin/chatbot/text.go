package chatbot

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/pkg/plugin/chatbot/llm"
)

// estimateTokens is how many tokens a text has at most, roughly. Each model
// counts differently, so it rather counts too many than too few.
func estimateTokens(s string) int {
	tokens, letters, digits := 0, 0, 0
	flush := func() {
		tokens += (letters+3)/4 + (digits+2)/3
		letters, digits = 0, 0
	}
	space := false
	for _, r := range s {
		isSpace := r == ' '
		switch {
		case r < 0x250 && unicode.IsLetter(r):
			if digits > 0 {
				flush()
			}
			letters++
			if r > unicode.MaxASCII {
				letters++
			}
		case r >= '0' && r <= '9':
			if letters > 0 {
				flush()
			}
			digits++
		case isSpace:
			flush()
			// A single space is part of the next word.
			if space {
				tokens++
			}
		default:
			flush()
			// Rare characters are split into their bytes.
			tokens += max(1, utf8.RuneLen(r)-1)
		}
		space = isSpace
	}
	flush()
	return tokens
}

// truncateTokens cuts a text to a number of tokens. It keeps the start, and
// with keepEnd also the end, where the question of a long message often is.
func truncateTokens(s string, limit int, keepEnd bool) string {
	if estimateTokens(s) <= limit {
		return s
	}
	const mark = " […] "
	limit -= estimateTokens(mark)
	if limit <= 0 {
		return ""
	}
	runes := []rune(s)
	tail := ""
	if keepEnd {
		// The longest end that fits in a third of the limit.
		lo, hi := 0, len(runes)
		for lo < hi {
			mid := (lo + hi + 1) / 2
			if estimateTokens(string(runes[len(runes)-mid:])) <= limit/3 {
				lo = mid
			} else {
				hi = mid - 1
			}
		}
		tail = strings.TrimSpace(string(runes[len(runes)-lo:]))
		limit -= estimateTokens(tail)
	}
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if estimateTokens(string(runes[:mid])) <= limit {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return strings.TrimSpace(strings.TrimSpace(string(runes[:lo])) + mark + tail)
}

var (
	mentionPattern     = regexp.MustCompile(`<@!?(\d+)>`)
	roleMentionPattern = regexp.MustCompile(`<@&\d+>`)
	customEmojiPattern = regexp.MustCompile(`<a?:(\w+):\d+>`)
	blankLines         = regexp.MustCompile(`\n{3,}`)
)

// plainContent is what a message says, in a form the model understands.
func plainContent(msg *discord.Message) string {
	names := make(map[string]string, len(msg.Mentions))
	for _, u := range msg.Mentions {
		names[u.ID.String()] = cleanName(displayName(&u.User, u.Member))
	}
	s := mentionPattern.ReplaceAllStringFunc(msg.Content, func(m string) string {
		if name := names[mentionPattern.FindStringSubmatch(m)[1]]; name != "" {
			return "@" + name
		}
		return "@someone"
	})
	s = roleMentionPattern.ReplaceAllString(s, "@role")
	s = customEmojiPattern.ReplaceAllString(s, ":$1:")
	s = linkPattern.ReplaceAllStringFunc(s, describeLink)

	if n := len(msg.Attachments); n > 0 {
		var files []string
		for _, a := range msg.Attachments[:min(n, 3)] {
			files = append(files, a.Filename)
		}
		s += fmt.Sprintf(" [sent %d file(s) you can't open: %s]", n, strings.Join(files, ", "))
	}
	for _, sticker := range msg.Stickers {
		s += " [sent the sticker " + sticker.Name + "]"
	}
	return cleanUntrusted(s)
}

// cleanUntrusted removes what could end a text's place in the prompt.
func cleanUntrusted(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\n':
			return r
		case r == '\t':
			return ' '
		case unicode.IsControl(r), r == '\u2028', r == '\u2029':
			return -1
		// Text people can't see.
		case r >= 0xE0000 && r <= 0xE007F, r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069:
			return -1
		}
		return r
	}, s)
	s = llm.StripSpecialTokens(s)
	s = blankLines.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

func displayName(u *discord.User, m *discord.Member) string {
	if m != nil && m.Nick != "" {
		return m.Nick
	}
	if u.DisplayName != "" {
		return u.DisplayName
	}
	return u.Username
}

// cleanName keeps a name on its line, and from looking like the end of one.
func cleanName(name string) string {
	name = cleanUntrusted(name)
	name = strings.Map(func(r rune) rune {
		switch r {
		case ':', '\n', '[', ']', '<', '>':
			return ' '
		}
		return r
	}, name)
	name = strings.Join(strings.Fields(name), " ")
	if r := []rune(name); len(r) > 32 {
		name = strings.TrimSpace(string(r[:32]))
	}
	if name == "" {
		return "Member"
	}
	return name
}

// cleanReply makes the model's answer safe to send. names are the members in
// the prompt.
func cleanReply(text string, p *Personality, names []string) string {
	text = cleanUntrusted(text)

	// It sometimes starts with its own name, like the lines in the prompt.
	if after, ok := cutNamePrefix(text, p.Name); ok {
		text = after
	}
	// And sometimes goes on with what others might say.
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		speaks := slices.ContainsFunc(names, func(name string) bool {
			_, ok := cutNamePrefix(line, name)
			return ok
		})
		if speaks {
			lines = lines[:i]
			break
		}
		if after, ok := cutNamePrefix(line, p.Name); ok {
			lines[i] = after
		}
	}
	text = strings.TrimSpace(strings.Join(lines, "\n"))

	// Mentions are also turned off when sending. This keeps them from looking
	// like one.
	text = mentionPattern.ReplaceAllString(text, "someone")
	text = roleMentionPattern.ReplaceAllString(text, "everyone with the role")
	for _, word := range []string{"everyone", "here"} {
		text = regexp.MustCompile(`(?i)@`+word).ReplaceAllString(text, "@\u200b"+word)
	}
	return text
}

func cutNamePrefix(line, name string) (string, bool) {
	line = strings.TrimSpace(line)
	trimmed := strings.TrimLeft(line, "*[")
	if len(trimmed) < len(name) || !strings.EqualFold(trimmed[:len(name)], name) {
		return line, false
	}
	rest := strings.TrimLeft(trimmed[len(name):], "*]")
	if after, ok := strings.CutPrefix(rest, ":"); ok {
		return strings.TrimLeft(after, "* "), true
	}
	return line, false
}

const maxMessageLength = 2000

// splitMessage splits a text into messages of the length Discord allows, at
// the end of a paragraph, line, sentence or word.
func splitMessage(s string, maxParts int) []string {
	var parts []string
	runes := []rune(s)
	for len(runes) > 0 && len(parts) < maxParts {
		if len(runes) <= maxMessageLength {
			parts = append(parts, string(runes))
			break
		}
		// Room for closing a code block.
		window := string(runes[:maxMessageLength-8])
		cut := -1
		for _, sep := range []string{"\n\n", "\n", ". ", " "} {
			if i := strings.LastIndex(window, sep); i > len(window)/2 {
				cut = i + len(sep)
				break
			}
		}
		if cut < 0 {
			cut = len(window)
		}
		part := window[:cut]
		rest := runes[utf8.RuneCountInString(part):]
		if strings.Count(part, "```")%2 == 1 {
			part += "\n```"
			rest = append([]rune("```\n"), rest...)
		}
		if part = strings.TrimSpace(part); part != "" {
			parts = append(parts, part)
		}
		runes = []rune(strings.TrimLeft(string(rest), " \n"))
	}
	return parts
}
