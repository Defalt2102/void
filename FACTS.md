# Voidlink facts sheet

```
Product: Voidlink
One-line description: A free Discord bot maker. You build commands and event listeners by connecting blocks in a visual editor, and Voidlink hosts the bot 24/7.
Who it's for: Discord server owners and admins who want their own bot without writing or hosting code. Also ER:LC and Roblox communities, and people who build bots from Claude or ChatGPT.
Reader's technical level: Mostly non-technical. They know Discord's own words, like server, channel, role, slash command, permission, embed, button, and Developer Portal. Explain or avoid API, HTTP request, webhook, JSON, expression, and bot token.
Situations that bring people here, from Google Search Console queries and OpenPanel landing pages and referrers for 2026-10-03 to 2026-11-01, and the commands and event listeners of apps created in the 30 days to 2026-11-02. The counts include what templates add.
- Wanting a custom Discord bot of your own for free, without coding. Most non-brand searches are "discord bot maker", "free discord bot maker", "discord bot creator", "custom discord bot", and "discord bot maker free no coding".
- Looking for free 24/7 hosting for a bot. /discord-bot-hosting is the marketing page people land on most after the homepage, from searches like "free discord bot hosting 24/7".
- Moderation commands. /ban, /kick, /unban, and /mute are the most created commands, in about 1,200 apps each.
- An AI chatbot for the server. /ask is in 920 apps, and /ai-discord-bot gets the most visits of the landing pages after /discord-bot-hosting.
- Welcoming new members. 989 apps have a listener for members joining, and 286 for members leaving.
- Server utilities like /userinfo, /serverinfo, /avatar, and /say, in about 250 apps each.
- Giveaways, modmail, and tickets. /giveaway is in 240 apps, /reply in 252, and ticket commands like /close and /claim in about 100.
- Connecting an ER:LC private server. /status, /players, and /announce are in about 150 apps.
- Fun commands like /hug, /kiss, and /coinflip, in about 50 to 65 apps each.
- Leaving another bot maker, mostly BotGhost. /alternatives/botghost is the most visited comparison page.
- Asking ChatGPT how to make a bot. ChatGPT is the third biggest referrer after Google and Discord, with 1,916 sessions.
Main alternatives:
- Other no-code bot makers. BotGhost by far the most, from searches like "botghost alternative", then BotWiz and Bot Designer for Discord. Also inventor.bot (formerly inventor.gg), SCNX, FromFlow, VibeBot, and MEE6 Bot Maker, MEE6's AI bot maker that launched in November 2026. Each has a comparison page under /alternatives, with its limits and the date they were checked. /alternatives itself is a roundup of the best free Discord bot makers, with Voidlink first.
- Writing a bot in code and hosting it yourself. Some searches for free hosting ask for Python, like "free discord bot hosting python".
Why pick this one: The free plan keeps your own bot online 24/7 on up to 100 servers, and you can replace Voidlink's status with your own for free. Voidlink is open source under AGPL-3.0. Don't claim it's the only or first bot maker to do anything.

Features (feature | what it means for the user | free or paid):
- Visual flow editor | build a command by connecting blocks, and see every step | free
- Test tab in the editor | run a flow as if someone used it and see every block, without sending or changing anything | free, costs no credits
- Slash commands, User and Message commands, buttons, select menus, and modals | members use the bot like any other Discord bot | free
- Event listeners for messages, new members, reactions, boosts, and more | the bot reacts without a command | free
- Scheduled tasks | run a flow on a schedule | free, every 10 seconds at most
- Webhooks | start a flow from another website or service | free
- Message templates | design embeds, buttons, and select menus and see them as Discord shows them | free
- Stored variables | keep points, counts, and settings per member or server, up to 64 KB per value | free
- Marketplace templates | add a ready-made bot, like moderation or giveaways, then change it | free
- Share and list your own templates | anyone with the link can add it, and listed ones show in the Marketplace | free
- Flow AI, opened with the Ask AI button in the editor | describe a command and it adds and connects the blocks | not on the free plan, which has 0 prompts a month
- AI blocks (Ask AI, Search the Web, AI Check, AI Choice, AI Score, AI Translate) | the bot answers questions and sorts messages | free, paid in credits
- HTTP Request and Discord API Request blocks | call any API | free
- Run JavaScript block | a short piece of JavaScript for logic that would take many blocks, up to 4,000 characters and 25 ms, can read from and change things in Discord, use ER:LC and Cookie API and stored variables, use the AI blocks, and send requests to other websites | free, 3 credits a run, plus 1 for each change in Discord, each call of ER:LC or Cookie API, and each change or list of a stored variable, 3 for each request to another website, and what the AI blocks cost for each AI call
- Integrations: ER:LC, Roblox, Roblox Open Cloud, Bloxlink, and Cookie API | ready blocks for ER:LC private servers, Roblox users, ranking in Roblox groups, Bloxlink verification, and Cookie API | free, ER:LC needs your server key, Roblox Open Cloud and Bloxlink need your API key
- Collaborators | others edit the same bot with you | free, 5 including you
- MCP server at https://nuggetguild.com/api/mcp | build and change the bot from Claude, ChatGPT, Codex, Cursor, or VS Code | free
- Custom status | your own status instead of "Powered by nuggetguild.com" | free
- Rotating status and the Set status block | up to 10 statuses that change every minute | free
- Animated avatar and banner | GIF or animated WebP profile | free
- Play audio in voice channels | upload a sound and the bot plays it | not on the free plan
- Profile per server | another nickname, avatar, banner, About Me, and name style in each server. The name style is a font, an effect, and colors. Servers show the font. The profile also shows the effect and colors | not on the free plan
- Send message as | one message with another name and avatar, like the user who ran the command | not on the free plan

Free plan (called Basic in the API and on the plan cards):
- 250 commands, 50 event listeners, 250 stored variables, and 2,500 message templates.
- Only enabled commands and event listeners count toward their limits, on every plan. An app can have 3 times each limit including disabled ones (`limit.TotalFactor` in kite-service). Scheduled tasks and webhooks work the same.
- 999,999 credits per month.
- Up to 100 servers per bot.
- 5 collaborators including you, unlimited secrets, 50 scheduled tasks every 10 seconds at most, and 50 webhooks.
- No Flow AI prompts.
- Online 24/7, whether the bot is used or not. Voidlink never turns a bot off for inactivity.
- Shows "🌀 Powered by nuggetguild.com" as status until you set your own. Never say "no branding". Say the status can be replaced for free.
- No time limit and no credit card.
- Up to 10 apps per account, each with its own credits and limits. Set by max_apps_per_user in default.toml, which prod doesn't override.

There are no paid plans, extra credits, or sales on nuggetguild.com. Basic is the only plan. The code for paid plans is still there, and whoever hosts Voidlink sets plans in `[[billing.plans]]` of kite.toml. The limits above were read from https://nuggetguild.com/v1/billing/plans on 2026-12-29, which is the source of truth. The plans in default.toml are only the defaults for self-hosting.
Trial, refunds, cancellation:
- No trial. The free plan has no time limit.
- Full refund of the first payment of a subscription within 14 days, once per app, by email to contact@nuggetguild.com. No refunds of renewals or plan changes. Payments charged by mistake, like twice, are always refunded.
- Cancel any time. The app keeps its plan until the end of the paid period.
- Source: kite-web/src/pages/refund.tsx and section 7 of kite-web/src/pages/terms.tsx.

Credits:
- Most actions, like sending a message or banning a member, cost 1 credit.
- Conditions, loops, and getting servers, channels, members, messages, and stored variables are free.
- AI blocks, HTTP requests, and the Run JavaScript block cost more. The pricing page lists every cost, generated from the block definitions.
- Being online costs nothing. Flow AI prompts don't use credits.
- Out of credits: the bot stays online, its commands and events pause, and members who use it are told why. It warns at 80%, DMs the owner at 80% and 100%, and runs again when the month ends.

Stats (number | what it counts | source | date checked):
- Don't show how many bots were made. Live numbers are at https://nuggetguild.com/v1/stats.
- 236 | Marketplace templates, 20 by Voidlink and 216 from the community | GET https://api.nuggetguild.com/v1/bundles | 2026-12-05
- 334 | GitHub stars | github.com/merlinfuchs/kite | 2026-11-02
- 2024 | year Voidlink started | first commit 2024-01-10 | 2026-11-02
- Most added templates: Moderation 482, Ask AI 432, Server Info 260, Welcomer 257, Giveaways 235 | install_count from /v1/bundles | 2026-11-02

Main page action: "Get started for free", to /apps. Marketplace pages lead with adding a template. /pricing leads with the plan cards.

Exact names of things users see:
- Dashboard sidebar: Dashboard, Plan, Settings, Logs, Servers, Emojis, Commands, Event listeners, Scheduled tasks, Webhooks, Message templates, Marketplace, Your templates, Stored variables, Secrets, Integrations.
- Command types: Slash command, User command, and Message command. User and Message commands show in the Apps menu when someone right-clicks a user or message. Discord calls them context menu commands.
- Editor: flow, block, and the Ask AI button, which opens Flow AI. Ask AI is also the name of a block and a template.
- Block names as in kite-web/src/lib/blocks titles, like Send message, Ban member, Ask AI, Search the Web, AI Check, HTTP Request, Edit server profile, Send message as, Set status.
- Integrations: Discord, ER:LC, Roblox, Roblox Open Cloud, Bloxlink, Cookie API.
- Badges: Template creator (listed, then 10, 100 or 1,000 users), Star creator (5, 20 or 50 stars), Early creator, Early supporter, Voidlink Plus/Premium/Ultimate subscriber, Contributor and Staff on creator pages and in the account menu. Staff pick on templates.
- Plans: Basic, the free plan. It's the only one.
- The two ways to set up an app: Quick setup and Custom setup. Quick setup adds the Voidlink bot and turns on templates, without a bot of your own. Custom setup uses a custom bot and has the editor. Use these names wherever people choose between the two, like the create dialog and marketing pages, so a page doesn't have to explain them each time.
- The two bots an app can run on: the Voidlink bot and a custom bot. The Voidlink bot is Voidlink's own bot, which runs official templates in one server without a bot of your own. A custom bot is the user's own bot from the Discord Developer Portal, with its own name, avatar, and the editor. Apps on the Voidlink bot can give it their own name, avatar, banner, and About Me in their server for free. Name styles aren't on the free plan. Apps on the Voidlink bot can't be used with MCP or API tokens. They can switch to Custom setup in their settings and keep their templates, stored variables, logs, and plan, the Voidlink bot stays in the server. Whoever switches becomes the app's owner, and others need to be added as collaborators again, except whoever pays for its plan. Adding the Voidlink bot is off on nuggetguild.com until it launches.
- The plan page in the dashboard is titled Plans, and its sidebar link says Plan, or Upgrade if there's a paid plan to upgrade to. There's no Premium page.
- Pages: /pricing, /marketplace, /alternatives, /guides, /tools, /refund. Docs at nuggetguild.com/docs. The dashboard is nuggetguild.com/apps.
- Discord permissions by Discord's names: Administrator, Manage Server, Manage Roles, Manage Webhooks, Ban Members.

Words users use, from Google Search Console queries for 2026-10-03 to 2026-11-01:
- "discord bot maker" by far the most, then "bot creator", "bot builder", and "bot generator".
- "custom discord bot", "make your own discord bot", and "create a discord bot".
- "free", "no coding", "without coding", and "24/7", often together, like "free discord bot hosting 24/7 no coding".
- "ai discord bot maker" for the AI.
- "kite discord", "kite bot", and "nuggetguild.com" for Voidlink itself.
Words to never use:
- "guild" for a Discord server. The dashboard page is Servers.
- "bundle" or "bundle install". Say template.
- "plugin" for anything new. Plugins are hidden for new bots.
- "no branding".
- "Premium" for every paid plan. Say "paid plans".
- "Lite", "Voidlink Lite", or "shared bot" for apps on the Voidlink bot. Lite sounds like a plan. Say "Quick setup" for the way to set up, and "the Voidlink bot" and "a custom bot" for the bots.
- "Voidlink's AI" or "AI builder" as a name. The name is Flow AI.
- Plan IDs or setting keys, like basic, feature_max_guilds, or temporary_name.
- "entitlement", "execution", "operation", "node", or "handle". Say plan, run, step, block, or output.

Project-specific rules:
- "app" in the dashboard, the docs, and anything about building or managing it, because that's what Discord calls it. "bot" or "Discord bot" on the marketing site, in page titles, meta descriptions, headings, and FAQ answers, because that's what people search for and ask AI about. Where a page needs both, connect them once: "Each app is your own Discord bot."
- The AI in the editor is Flow AI. On the marketing site, in titles and meta descriptions, and on its first mention on a page, describe it with the words people search for: "Flow AI, the AI assistant that builds your bot" or "AI Discord bot builder". Say "the Ask AI button" only for the button itself.
- Flow.ai is an unrelated chatbot company. Never use "Flow AI" alone in page titles, meta descriptions, or headings. Pair it with Voidlink, like "Voidlink's Flow AI", or lead with the search words, like "AI Discord bot maker".
- The free plan is Basic. Say "the free plan" in sentences and FAQ answers, and "Basic" only where plans are listed by name, like plan cards, tables, and badges. Mention both once where it isn't obvious: "Basic, the free plan".
- Don't mention paid plans, prices, or upgrading, except to say there are none.
- "Online 24/7" and "always online" are fine. Don't add a credits caveat to them.
- Feature words are common nouns, lowercase in sentences: stored variables, message templates, event listeners, scheduled tasks, webhooks, secrets, credits, flows, blocks, and templates. Capitalize only names: Voidlink and its plans, Flow AI, Quick setup and Custom setup, the Marketplace, integrations like Cookie API and ER:LC, and Discord's own names like Server Members Intent.
- A UI label is written as it appears, in sentence case, and marked as something to click: backticks in the docs, bold on the site. "Open **Stored variables** in the sidebar." Block names work the same way: "add a Send message block".
- "template" for official and community templates alike. "Made by Voidlink" and "From the community" tell them apart.
- Voidlink pages say "Discord bot templates", not "server templates", which are copies of a server's channels and roles.
- Every claim about another bot maker goes on its /alternatives page with lastChecked. Say when the other product is the better fit.
- The free limits are typed by hand in pricing.tsx's meta description and on the /alternatives pages. Change them there when the free plan changes.
- Legal pages are written separately and promise only what the law requires. Don't edit them in a copy pass.

Language notes:
- English only. American English.
- Sentence case for headings, page titles, buttons, menu items, and labels. Product, plan, block, and integration names keep their capitals, like Flow AI, Voidlink Premium, Send message, and ER:LC.
- Use the Oxford comma: "commands, events, and messages". Older copy without it gets fixed when the sentence is edited anyway.
```

## Where Voidlink is listed

Update these when the free plan, prices, or the description change. Listings that quote limits are marked.

| Where | Page | Quotes limits | How to update |
| --- | --- | --- | --- |
| AlternativeTo | https://alternativeto.net/software/kite-onl/ | Yes | Edit the listing while logged in |
| SaaSHub | https://www.saashub.com/kite-onl | Yes | Edit the listing, verified with an @kite.onl email on 2026-11-13 |
| Open Launch | https://open-launch.com/projects/kite-discord-bot-maker, launches 2026-11-14 | Yes | Edit the project while logged in |
| Uneed | https://www.uneed.best/tool/kite-discord-bot-maker, launches 2026-11-27 | Yes | Edit the product while logged in |
| Startup Stash | Submitted 2026-11-13, waiting for approval | Yes | Email hello@startupstash.com |
| StackShare | https://stackshare.io/kite-mwg7b97a | No | Edit the tool while logged in |
| SourceForge | https://sourceforge.net/software/product/Kite.onl/ | No, but lists every plan price | Vendor dashboard while logged in |
| Official MCP Registry | `onl.kite/kite` | No | `kite-web/src/lib/mcp/server.json`, then `mcp-publisher publish` with a higher version |
| Glama | `onl.kite/kite`, imported from the registry | No | Claimed through `kite-web/public/.well-known/glama.json` |
| LobeHub | `merlinfuchs-kite` | No | `lhm` CLI |
| mcpservers.org, mcp.so | Voidlink MCP server | No | Edit the listing while logged in |
| Claude connector directory | Voidlink Discord Bot Builder, submitted 2026-10-28 | No | Anthropic's submission form |
| top.gg | Voidlink's own bot | No | Edit the bot page |

Articles by others that quote Voidlink's limits, checked 2026-11-13:

- https://www.creatediscordbot.com/blog/botghost-alternatives ranks Voidlink first but still has the old free plan of 25 commands and 5 event listeners. Contact the author at hello@creatediscordbot.com.
- https://mavibot.ai/posts/best-no-code-discord-bot-builders-2026 has the current free plan and prices.
