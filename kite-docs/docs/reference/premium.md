---
sidebar_position: 10
---

# Free plan

Voidlink is free to use, and every app is on Basic, the free plan. It's the only plan, so there's nothing to buy or upgrade to. You can see its limits on the `Plans` page of your app.

## What the plan includes {#what-premium-changes}

Each app has its own limits:

- 999,999 [credits](./credit-system.md) per month
- 250 commands, 50 event listeners, 250 stored variables, and 2,500 message templates
- 50 scheduled tasks, which run every 10 seconds at most, and 50 webhooks
- 100 servers your app can be in
- 5 collaborators, including you
- A rotating status and the `Set status` block, which lets flows change your bot's status
- An animated avatar and banner for your bot

Only enabled commands and event listeners count toward the limit, so you can keep ones you don't need right now disabled instead of deleting them. An app can have up to 3 times its limit of each, enabled or not. Scheduled tasks and webhooks count the same way.

## What isn't included

- [Flow AI](../guides/flow-ai.md) prompts. You can build with AI from Claude or ChatGPT instead, see [MCP](../guides/mcp.md).
- The `Play audio` block
- Server profiles and the `Edit server profile` block
- The `Send message as` block

These blocks are in the editor, but they fail when they run.

If you host Voidlink yourself, you set the plans and their limits in your config.
