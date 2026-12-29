---
sidebar_position: 4.8
---

# Admin panel

The admin panel is where the admins of a self-hosted Voidlink decide which apps can run, ban users and send messages to users.

:::info

This guide is for people who host Voidlink themselves. If an admin disabled your app or it waits for approval, see [Approval](./managing-your-app.md#approval).

:::

## Becoming an admin

Admins are set in `kite.toml` by their Voidlink user ID, which is the `id` in the response of `/v1/users/@me` when you're logged in:

```toml
[app]
admin_user_ids = ["your-user-id"]
require_app_approval = true
```

Restart Voidlink afterwards. `Admin panel` is then in the menu under your avatar.

## Apps

`Apps` lists everyone's apps with their owner, server count and status. `Show content` lists the names of the commands, event listeners, messages and variables in an app.

- **Approve** lets an app run and starts it.
- **Disable** stops an app until an admin approves it again. The owner sees your reason and can't start the app themselves. For an app that waits for approval, it's called **Reject**.
- **Delete** removes the app with everything in it for good. The bot itself stays on Discord.
- **Ban owner** logs the owner out and stops all of their apps, until you lift the ban under `Bans`.
- **Message owner** sends them a popup.

### Approving new apps

With `require_app_approval = true`, new apps wait until an admin approves them. Their owner can set them up in the meantime. Apps made before you turned it on stay approved, and the admins' own apps don't have to wait.

Without it, someone whose app you disabled can delete it and add the same bot again. With it, the bot has to be approved again.

If the bot of your Discord server is set up with `discord.bot_token`, new apps are also posted in the channel `discord.review_channel_id`, and owners get a direct message when you approve, disable or delete their app.

## Popups

`Popups` shows a message in Voidlink to one user, by their Discord ID or username, or to everyone. They see it the next time they open Voidlink, or within 5 minutes if it's open, until they close it. Users who join later don't see older messages to everyone.

The list shows who has closed a popup. Deleting one takes it back from everyone who hasn't seen it.
