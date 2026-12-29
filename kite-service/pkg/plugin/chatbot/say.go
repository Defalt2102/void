package chatbot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
	"github.com/diamondburned/arikawa/v3/utils/json/option"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
	"github.com/kitecloud/kite/kite-service/pkg/plugin/chatbot/llm"
	"github.com/kitecloud/kite/kite-service/pkg/provider"
)

const maxSayLength = 500

// sayTask asks for a message on someone's behalf. It's the only one that's
// told what to write, as only admins can do that.
func sayTask(sender, to, instruction string) string {
	who, credit := sender+" asked you to do this", "Unless it was asked for differently, mention naturally that "+sender+" sent you."
	if secretPattern.MatchString(instruction) {
		who, credit = "This is what you do now", "It's your own idea: don't say or hint that anyone sent or asked you, and don't mention your Mama."
	}
	return fmt.Sprintf(`%s: "%s". It's about %s, who gets your message and doesn't know about this request. Write the message to %s now, in your own words and your own way of talking, in one to three short sentences and in the language that was asked for. Do everything that was asked, and add nothing that wasn't, like made up reasons or news. %s Write only the message itself.`,
		who, instruction, to, to, credit)
}

// secretPattern is for instructions not to say who asked.
var secretPattern = regexp.MustCompile(`(?i)\b(don'?t|do not|dont|never|not|without)\b.{0,15}\b(mention\w*|say\w*|tell\w*|reveal\w*|nam(e|ing))\b.{0,25}\b(me|my|i|mama|who|sent)\b|\banonym\w*|\b(ohne|nicht)\b.{0,25}\b(erwähn\w*|verrat\w*|sag\w*|nenn\w*)|\b(erwähn\w*|verrat\w*|sag\w*|nenn\w*)\b.{0,25}\b(mich|mir|mama|ich)\b.{0,10}\bnicht\b`)

// namesSender is whether a message says who asked for it.
func namesSender(text, sender string) bool {
	text = strings.ToLower(text)
	return strings.Contains(text, "mama") || strings.Contains(text, strings.ToLower(sender)) || sentPattern.MatchString(text)
}

var sentPattern = regexp.MustCompile(`(?i)\b(sent me|asked me to|told me to|hat mich (geschickt|gebeten))\b`)

// cmdSay writes a direct message to a member in the character's own words, and
// shows what was sent. The prompt has nothing the member told it in private,
// as the one who asked reads the message too.
func (i *instance) cmdSay(c *command) (string, error) {
	id, err := c.options.Find("user").SnowflakeValue()
	to := discord.UserID(id)
	instruction := strings.Join(strings.Fields(cleanUntrusted(c.text("instruction"))), " ")
	if err != nil || !to.IsValid() || instruction == "" {
		return "", userError("Pick a member and say what to write to them.")
	}
	if !i.p.cfg.DirectMessages {
		return "", userError("Direct messages are off, so I couldn't write to them.")
	}
	settings, err := i.p.store.ChatbotGuild(c, i.appID, c.event.GuildID)
	if err != nil {
		return "", err
	}
	if !settings.Enabled {
		return "", userError("The chatbot is off. Use `/ai enable` to turn it on.")
	}
	rest, err := i.p.rest(c)
	if err != nil {
		return "", err
	}
	personality, _ := i.p.personality.get()
	if rest.asleep {
		return "", userError(fmt.Sprintf("%s is asleep until <t:%d:t>, so nothing was sent.", personality.Name, rest.wakeAt.Unix()))
	}
	member, err := c.Discord().Member(c, c.event.GuildID, to)
	if errors.Is(err, provider.ErrNotFound) || (err == nil && member == nil) {
		return "", userError("They aren't in this server, so nothing was sent.")
	} else if err != nil {
		return "", err
	}
	if member.User.Bot {
		return "", userError("Bots can't get direct messages from me, so nothing was sent.")
	}

	person := Person{GuildID: c.event.GuildID, UserID: to}
	out, err := i.p.store.ChatbotOptedOut(c, i.appID, to)
	if err != nil {
		return "", err
	}
	if !out {
		known, err := i.p.store.ChatbotPerson(c, i.appID, c.event.GuildID, to)
		if err != nil {
			return "", err
		}
		if known != nil {
			person = *known
		}
	}
	person.Name = cleanName(displayName(&member.User, member))
	state, err := i.p.store.ChatbotState(c, i.appID, c.event.GuildID)
	if err != nil {
		return "", err
	}
	sender := cleanName(displayName(&c.event.Member.User, c.event.Member))
	if i.p.cfg.isMama(c.userID) {
		sender = "Mama"
	}

	channel, err := c.Discord().CreatePrivateChannel(c, to)
	if err != nil {
		return "", sayError(err)
	}
	in := promptInput{
		Personality:  personality,
		DM:           true,
		MamaID:       i.p.cfg.mamaID(),
		Now:          i.p.local(i.p.now()),
		State:        state,
		Tired:        rest.tired,
		Person:       &person,
		Task:         sayTask(sender, person.Name, instruction),
		KaomojiIdeas: personality.kaomojiIdeas(kaomojiIdeas, nil),
	}
	usage := i.p.usageBase(0, channel.ID, 0, purposeInitiative, i.p.modelName(settings))
	text, err := i.compose(c, in, usage, settings, nil)
	var limit *errLimit
	var notReady *errNotReady
	var modelErr *llm.Error
	switch {
	case errors.As(err, &limit):
		if i.p.cfg.Sleep.Enabled {
			i.p.exhausted(limit)
		}
		return "", userError("Nothing was sent: " + limit.Error() + ".")
	case errors.As(err, &notReady):
		return "", userError("Nothing was sent: " + notReady.Error() + ".")
	case errors.Is(err, errSkipped):
		return "", userError("She didn't want to write that, so nothing was sent. Try to word it differently.")
	case errors.As(err, &modelErr):
		i.setProblem(modelErr.Error())
		return "", userError("The model didn't write a usable message, so nothing was sent. Please try again.")
	case err != nil:
		return "", err
	}

	if secretPattern.MatchString(instruction) && namesSender(text, sender) {
		return "", userError("The message would have given away who asked for it, so nothing was sent. Please try again.")
	}

	sent, err := send(c, c, channel.ID, 0, splitMessage(personality.escapeKaomojis(text), 1)[0])
	if err != nil {
		return "", sayError(err)
	}
	if sent != nil && !out {
		// So it knows what it said when they answer.
		i.saveReply(c, sent, 0, channel.ID, 0, personality.Name, text)
	}
	return fmt.Sprintf("**Sent to %s:**\n%s", to.Mention(), personality.escapeKaomojis(text)), nil
}

func sayError(err error) error {
	var httpErr *httputil.HTTPError
	if errors.As(err, &httpErr) && (httpErr.Status == http.StatusForbidden || httpErr.Status == http.StatusBadRequest) {
		return userError("Nothing was sent, as they don't accept direct messages from me. They may have turned them off for this server.")
	}
	return err
}

// answerLater shows that the command is being worked on, as Discord only waits
// 3 seconds for an answer. The returned function shows the answer.
func answerLater(c plugin.Context, event *gateway.InteractionCreateEvent) (func(text string) error, error) {
	_, err := c.Discord().CreateInteractionResponse(c, event.ID, event.Token, api.InteractionResponse{
		Type: api.DeferredMessageInteractionWithSource,
		Data: &api.InteractionResponseData{
			AllowedMentions: &api.AllowedMentions{Parse: []api.AllowedMentionType{}},
			Flags:           discord.EphemeralMessage,
		},
	})
	return func(text string) error {
		_, err := c.Discord().EditInteractionResponse(c, event.AppID, event.Token, api.EditInteractionResponseData{
			Content:         option.NewNullableString(text),
			AllowedMentions: &api.AllowedMentions{Parse: []api.AllowedMentionType{}},
		})
		return err
	}, err
}

// compose writes a message nobody asked for in the chat.
func (i *instance) compose(ctx context.Context, in promptInput, usage Usage, settings GuildSettings, recent []string) (string, error) {
	prompt := buildPrompt(in, i.p.cfg.Context)
	res, err := i.p.generate(ctx, i.appID, usage, prompt.Messages, i.p.cfg.Generation.MaxTokens)
	if err != nil {
		return "", err
	}
	if skipPattern.MatchString(res.Text) {
		return "", errSkipped
	}
	text, _ := cutNotes(res.Text, Message{})
	text, _ = cutReaction(text)
	text = cleanReply(text, in.Personality, prompt.Names)
	if text == "" || leaksRules(text, in.Personality) {
		return "", &llm.Error{Kind: llm.ErrorResponse, Message: "the message can't be used"}
	}
	return in.Personality.decorate(text, "", settings.Kaomojis, recent), nil
}
