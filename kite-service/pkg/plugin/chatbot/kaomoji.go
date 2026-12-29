package chatbot

import (
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// How often a reply without a kaomoji gets one.
const (
	KaomojisAlways    = "always"
	KaomojisSometimes = "sometimes"
	KaomojisModel     = "model"
)

var (
	// Faces are in brackets, maybe with arms or sparkles around them.
	bracketPattern = regexp.MustCompile(`[^\s\w()（）*]{0,4}[(（][^()（）\n]{1,24}[)）][^\s\w()（）.,!?]{0,8}`)
	barePattern    = regexp.MustCompile(`[>＞][_﹏.][<＜]|\^[_.]?\^|[Tt]_[Tt]|[Oo]_[Oo]|[uU]w[uU]|¯\\?_\(ツ\)_/¯`)
)

// kaomojiSpans are where the text has kaomojis, as byte offsets in order.
func (p *Personality) kaomojiSpans(text string) [][2]int {
	var spans [][2]int
	add := func(from, to int) {
		if !slices.ContainsFunc(spans, func(s [2]int) bool { return from < s[1] && s[0] < to }) {
			spans = append(spans, [2]int{from, to})
		}
	}

	// The known ones first, as patterns can miss a part of them.
	var known []string
	for _, list := range p.Kaomojis {
		known = append(known, list...)
	}
	slices.SortFunc(known, func(a, b string) int { return len(b) - len(a) })
	for _, k := range known {
		for from := 0; k != ""; {
			i := strings.Index(text[from:], k)
			if i < 0 {
				break
			}
			add(from+i, from+i+len(k))
			from += i + len(k)
		}
	}
	for _, m := range bracketPattern.FindAllStringIndex(text, -1) {
		if isFace(text[m[0]:m[1]]) {
			add(m[0], m[1])
		}
	}
	for _, m := range barePattern.FindAllStringIndex(text, -1) {
		add(m[0], m[1])
	}
	slices.SortFunc(spans, func(a, b [2]int) int { return a[0] - b[0] })
	return spans
}

// isFace tells a face from words in brackets. It has symbols, and at most a
// few letters, which aren't next to each other.
func isFace(s string) bool {
	symbols, run := 0, 0
	for _, r := range s {
		if unicode.IsLetter(r) && r < 0x250 {
			if run++; run > 2 {
				return false
			}
			continue
		}
		run = 0
		if r > unicode.MaxASCII {
			symbols++
		}
	}
	return symbols >= 2
}

// escapeKaomojis keeps Discord from reading parts of a kaomoji as formatting,
// like the ` in (ﾉ´ヮ`)ﾉ or the * in ﾉ*:･ﾟ✧.
func (p *Personality) escapeKaomojis(text string) string {
	// Code blocks show everything as it is.
	blocks := strings.Split(text, "```")
	for i := 0; i < len(blocks); i += 2 {
		var b strings.Builder
		last := 0
		for _, span := range p.kaomojiSpans(blocks[i]) {
			b.WriteString(blocks[i][last:span[0]])
			escaped := false
			for _, r := range blocks[i][span[0]:span[1]] {
				if strings.ContainsRune("*_`~|", r) && !escaped {
					b.WriteByte('\\')
				}
				b.WriteRune(r)
				escaped = r == '\\'
			}
			last = span[1]
		}
		b.WriteString(blocks[i][last:])
		blocks[i] = b.String()
	}
	return strings.Join(blocks, "```")
}

var escapedMarkdown = regexp.MustCompile("\\\\([*_`~|])")

// unescape undoes escapeKaomojis, so the model doesn't pick up backslashes.
func unescape(text string) string {
	return escapedMarkdown.ReplaceAllString(text, "$1")
}

// Words that show the mood of a reply, in English and German. The first list
// with a match counts.
var moods = []struct {
	name  string
	words []string
}{
	{"sad", []string{"sorry", "sad", "miss you", "unfortunately", "oh no", "traurig", "leider", "schade", "tut mir leid", "vermiss"}},
	{"caring", []string{"take care", "take a break", "rest", "drink", "proud of", "hug", "here for you", "pass auf dich auf", "ruh dich", "pause", "stolz", "umarm", "für dich da"}},
	{"shy", []string{"um,", "um…", "e-eh", "blush", "thank you", "you're too kind", "ähm", "danke", "verlegen", "rot werd"}},
	{"sleepy", []string{"good night", "sleep", "tired", "yawn", "gute nacht", "schlaf", "müde", "gähn"}},
	{"excited", []string{"yay", "congrat", "amazing", "you did it", "can't wait", "juhu", "glückwunsch", "geschafft", "unglaublich"}},
	{"surprised", []string{"eh?!", "what?!", "huh?!", "wow", "wait,", "no way", "was?!", "echt?!"}},
	{"pouty", []string{"hmph", "not fair", "unfair", "pout", "hmpf", "gemein"}},
	{"love", []string{"love you", "adore", "my heart", "hab dich lieb", "mama"}},
	{"animals", []string{"kitty", "kitten", "puppy", "bunny", "meow", "katze", "hündchen", "häschen"}},
	{"food", []string{"cookie", "cake", "tea", "snack", "yum", "keks", "kuchen", "lecker"}},
	{"working", []string{"dust", "sweep", "cleaning", "tidy", "putze", "aufräum"}},
	{"playful", []string{"hehe", "tease", "suspicious", "scandal", "guild rules", "hihi", "verdächtig", "frech"}},
	{"thinking", []string{"hmm", "maybe", "i wonder", "not sure", "vielleicht", "ich frage mich", "nicht sicher"}},
}

// Words of someone who shouldn't get a decoration added to their answer.
var seriousPattern = regexp.MustCompile(`(?i)\b(suicid\w*|kill(ing)? myself|self.?harm\w*|want to die|passed away|died|funeral|cancer|abus(e|ed|ive)|suizid\w*|selbstmord\w*|umbringen|ritze\w*|sterben|gestorben|beerdigung|krebs|missbrauch\w*)\b`)

func mood(reply string) string {
	lower := strings.ToLower(reply)
	for _, m := range moods {
		for _, word := range m.words {
			if strings.Contains(lower, word) {
				return m.name
			}
		}
	}
	return "happy"
}

// kaomojiIdeas picks a few from different moods, so the model uses more than
// the ones it knows by heart.
func (p *Personality) kaomojiIdeas(n int, recent []string) []string {
	var lists [][]string
	for _, list := range p.Kaomojis {
		list = slices.DeleteFunc(slices.Clone(list), func(k string) bool { return slices.Contains(recent, k) })
		rand.Shuffle(len(list), func(a, b int) { list[a], list[b] = list[b], list[a] })
		lists = append(lists, list)
	}
	rand.Shuffle(len(lists), func(a, b int) { lists[a], lists[b] = lists[b], lists[a] })
	var res []string
	for round := 0; len(res) < n; round++ {
		found := false
		for _, list := range lists {
			if round < len(list) && len(res) < n {
				res, found = append(res, list[round]), true
			}
		}
		if !found {
			break
		}
	}
	return res
}

// kaomoji picks any for a mood.
func (p *Personality) kaomoji(mood string) string {
	list := p.Kaomojis[mood]
	if len(list) == 0 {
		return ""
	}
	return list[rand.IntN(len(list))]
}

// decorate adds a fitting kaomoji to a reply that came without one, as models
// forget about them in long conversations. recent are ones not to repeat.
func (p *Personality) decorate(reply, question, level string, recent []string) string {
	switch {
	case level == KaomojisModel,
		len(p.kaomojiSpans(reply)) > 0,
		strings.HasSuffix(reply, "```"),
		seriousPattern.MatchString(question), seriousPattern.MatchString(reply),
		level == KaomojisSometimes && rand.IntN(2) == 0:
		return reply
	}
	list := p.Kaomojis[mood(reply)]
	if len(list) == 0 {
		list = p.Kaomojis["happy"]
	}
	fresh := slices.DeleteFunc(slices.Clone(list), func(k string) bool { return slices.Contains(recent, k) })
	if len(fresh) == 0 {
		fresh = list
	}
	if len(fresh) == 0 {
		return reply
	}
	return reply + " " + fresh[rand.IntN(len(fresh))]
}
