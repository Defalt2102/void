package chatbot

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"regexp"
	"strings"
	"unicode"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
)

var (
	// reactionPattern is how the model asks for a reaction, see the rules.
	reactionPattern = regexp.MustCompile(`(?i)\[\s*react(?:ion)?\s*:\s*([^\]\n]{0,40})\]`)
	// Something nice said to the chatbot, for when the model forgets.
	kindPattern = regexp.MustCompile(`(?i)\b(good (girl|job|maid|nugg\w*)|well done|great job|thank(s| you)|thx|love (you|u|ya)|ily|(so|very|too|really|super) (cute|sweet|adorable|kind|precious)|cutie\w*|adorable|sweetie|head ?pat\w*|pats?|hugs?|cuddles?|proud of you|you'?re (the best|amazing|awesome|cute|sweet|great)|danke\w*|hab dich lieb|liebe dich|(so|sehr|voll) (süß|lieb|niedlich)|gut gemacht|brav\w*|knuddel\w*|umarm\w*|stolz auf dich)\b`)
	// Unless it's the opposite.
	unkindPattern = regexp.MustCompile(`(?i)\b(no|not|never|don'?t|hate|stupid|shut up|bad|nicht|kein\w*|hasse|dumm|blöd)\b`)
)

func isKind(content string) bool {
	return kindPattern.MatchString(content) && !unkindPattern.MatchString(content) && !seriousPattern.MatchString(content)
}

// cutReaction takes the reaction the model asked for out of its answer.
func cutReaction(text string) (rest, emoji string) {
	if m := reactionPattern.FindStringSubmatch(text); m != nil {
		if e := strings.TrimSpace(m[1]); isEmoji(e) {
			emoji = e
		}
	}
	return strings.TrimSpace(reactionPattern.ReplaceAllString(text, "")), emoji
}

// isEmoji is whether it can be one emoji. Discord has the last word.
func isEmoji(s string) bool {
	runes := []rune(s)
	if len(runes) == 0 || len(runes) > 8 {
		return false
	}
	for _, r := range runes {
		if r <= unicode.MaxASCII || unicode.IsLetter(r) || unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// react adds the reaction the model picked to the message, or one for a kind
// message. It returns whether there's one now.
func (i *instance) react(ctx context.Context, c plugin.Context, r request, emoji string, p *Personality) bool {
	if emoji == "" && !r.uninvited && len(p.Reactions) > 0 && isKind(r.msg.Content) {
		emoji = p.Reactions[rand.IntN(len(p.Reactions))]
	}
	if emoji == "" {
		return false
	}
	if err := c.Discord().CreateMessageReaction(ctx, r.msg.ChannelID, r.msg.ID, discord.APIEmoji(emoji)); err != nil {
		// It may lack the permission, and the reply still counts.
		slog.Debug("The chatbot couldn't react", slog.String("app_id", i.appID), slog.String("error", err.Error()))
		return false
	}
	return true
}
