---
sidebar_position: 4.7
---

# AI chatbot

The chatbot lets a character with its own personality and memory chat with the members of a server. It comes with Nuggette, the cheerful and shy maid of the Nugget Guild, who talks in kaomojis (⁄ ⁄•⁄ω⁄•⁄ ⁄)

:::info

This guide is for people who host Voidlink themselves. The chatbot uses the host's API key, so only the host can set it up, and only for the apps and servers they pick. It's off by default.

:::

## Setting it up

1. Enable the `Message Content Intent` in the `Bot` section of the [Discord Developer Portal](https://discord.com/developers/applications). The bot also needs the permissions to view channels, send messages and read message history.
2. Get the ID of your app, which is in the address of its page in the dashboard after `/apps/`, and the ID of your server. For that, turn on `Developer Mode` in Discord's settings, then right-click the server and choose `Copy Server ID`.
3. Copy `kite-service/.env.example` to a file called `.env`, fill in the IDs, and pass it to Voidlink. In Docker Compose that's `env_file: .env`.
4. Restart Voidlink. It creates the chatbot's tables in the database and adds the chatbot to the app. The `/ai` command shows up in Discord a few seconds later.
5. Run `/ai enable` in your server and mention the bot.

With the settings from `.env.example`, it answers with a fixed test reply that costs nothing. Once that works, switch to a real model.

### Using a real model

Nothing is sent to a model until all of this is set:

- `RUNPOD_API_KEY`: your key. It's only read from the environment, and it's never logged.
- `KITE_CHATBOT__MODEL=cogito`
- `KITE_CHATBOT__MODELS__COGITO__INPUT_PRICE` and `KITE_CHATBOT__MODELS__COGITO__OUTPUT_PRICE`: what the model costs in USD per million tokens. Look it up in your Runpod account, as the prices Runpod publishes for this model contradict each other. The cost limits are only as good as these numbers.
- `KITE_CHATBOT__LIVE_REQUESTS=true`

Then run `/ai status` to see if anything is missing.

:::caution

Runpod no longer has a documentation page for Deep Cogito v2 Llama 70B. Send one message first, and check `/ai status`, `/ai usage` and your Runpod bill before you open the chatbot to everyone. If the model is gone or its format is different, see [Other models](#other-models).

:::

### Settings

All settings and what they do are in `kite-service/internal/config/default.toml`, in the sections that start with `chatbot`. To change one, add it to your `kite.toml`, or set an environment variable: `chatbot.memory.retention_days` is `KITE_CHATBOT__MEMORY__RETENTION_DAYS`.

The limits for requests, tokens and cost per day and month are for all servers together. A request counts with the most it can cost before it's sent. By default they're 500 requests, 1 million tokens and $1 a day, and 5,000 requests, 10 million tokens and $10 a month.

## When it answers

- When someone mentions it or replies to it, in every channel it isn't turned off in.
- To every message in AI channels, which you set with `/ai enable channel:`.
- Now and then without being asked, in channels where you turn that on with `/ai settings spontaneous:`.

It waits 2 seconds for more messages of the same person, answers one after the other in each channel, and waits 5 seconds between answers to the same member. It never answers bots, never pings anyone, and doesn't work in direct messages.

## Commands

These need the `Manage Server` permission:

| Command | What it does |
| --- | --- |
| `/ai enable` | Turns the chatbot on, or makes a channel an AI channel |
| `/ai disable` | Turns it off, in the server or in one channel |
| `/ai status` | Shows if it works, and what's missing |
| `/ai settings` | Shows and changes the cooldown, kaomojis, learning, spontaneous messages, and where a channel's memories can come up |
| `/ai usage` | Shows requests, tokens, response time and estimated costs |
| `/ai model` | Shows the models from the config and picks one |
| `/ai personality` | Shows the personality and if its file has an error |
| `/ai clearcontext` | Forgets the conversation in this channel, but not the memories |
| `/ai reset` | Deletes all settings, messages and memories of the server |

Everyone can use these:

| Command | What it does |
| --- | --- |
| `/ai remember` | Remembers something about you. Admins can add memories about the server. |
| `/ai memories` | Shows what it remembers about you or the server, and lets you opt out |
| `/ai forget` | Deletes one of your memories, or everything about you. Admins can delete the server's. |

Only you see the replies to these commands. Admins can't see what it remembers about other members.

## Memory and privacy

- **Conversations:** Once it took part in a channel, it keeps the channel's messages for 30 days. It reads the last 50 when it answers, along with the messages the current one replies to and up to 10 older ones of the same person on the topic.
- **Summary:** After every 30 new messages it updates a short summary of the channel, which is one more request to the model.
- **Memories:** In the same request it notes facts members say about themselves, and lore of the server. It keeps up to 20 per member and 100 per server, and uses the 10 that fit best. Nobody can add facts about someone else.
- **What it doesn't keep:** It removes email addresses, phone numbers, addresses, passwords and keys from messages before they're stored or sent to the model. It doesn't learn guesses, or facts about health, religion, politics, sexuality or money. This works with word lists, so it can miss something.
- **Private channels:** What's said in a channel only comes up in other channels if everyone in the server can read it. Servers never share anything.
- **Deleting:** When a message is deleted, what was learned from it is deleted too. `/ai forget memory:all` deletes everything about you, and `/ai memories privacy:Opt out` also keeps it from storing anything new. If you still mention it, that message is sent to the model for the answer.

Messages are sent to the service that runs the model, like Runpod. Let your members know.

## Changing the personality

The personality is in `kite-service/pkg/plugin/chatbot/nuggette.toml`: who the character is, how they talk, the lines for when they can't answer, and the kaomojis for each mood. To change it:

1. Copy the file and edit the copy.
2. Make it available to Voidlink. In Docker Compose, add `./personality.toml:/root/personality.toml` to the volumes.
3. Set `KITE_CHATBOT__PERSONALITY_FILE=/root/personality.toml` and restart Voidlink.

After that, edits apply with the next message. If the file has an error, the last version that worked is used, and `/ai personality` shows the error.

When the model forgets the kaomoji, Voidlink adds one that fits the mood, unless the conversation is about something serious. Change how often with `/ai settings kaomojis:`.

## Other models

Each entry in `chatbot.models` is a model admins can pick with `/ai model`. They can use Runpod, any service with an API like OpenAI's, or [Ollama](https://ollama.com) on your own computer. Add them to `kite.toml`:

```toml
[chatbot]
model = "local"

[chatbot.models.local]
provider = "ollama"
base_url = "http://host.docker.internal:11434"
model = "llama3.3:70b"
stream = true

[chatbot.models.hosted]
provider = "openai"
base_url = "https://api.example.com/v1"
model = "name-of-the-model"
api_key_env = "HOSTED_API_KEY"
input_price = 0.5
output_price = 1.5
```

`api_key_env` is the name of the environment variable with the key, not the key itself. Memories and settings stay the same when you switch.

Services don't support the same parameters. By default, only the ones known to work are sent: Runpod gets everything but `repetition_penalty`, services like OpenAI get `temperature`, `top_p` and `max_tokens`, and Ollama gets all of them. If yours supports more, list them, like `parameters = ["temperature", "top_p", "top_k", "max_tokens"]`.

For Runpod, `input_format` is how the conversation is sent:

- `prompt`: as one text, like Runpod documents it for its public text models
- `messages`: as a list of messages
- `vllm`: for your own vLLM endpoints, also with `repetition_penalty` and `stream`

Set `mode` to `async` to use `/run` instead of `/runsync`. Both check on the job until it's done.
