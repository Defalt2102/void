---
sidebar_position: 3
---

# Managing your app

## Dashboard

The dashboard of your app shows how many commands, event listeners and message templates it has, how many [credits](../reference/credit-system.md) it used this month, and how many errors and warnings it logged in the last 24 hours.

Click on `Invite app` to add your bot to a server with `Add app to server`, or to your own Discord account with `Add app to account`. See [User-installable apps](./user-installable-apps.md) for the second one.

## Settings

You can find these on the `Settings` page of your app.

- **Start and stop**: `Stop app` takes your bot offline, and nothing it does runs until you click `Start app`. Voidlink also stops your app when its token stops working. When it runs out of credits, its commands and events pause until it has credits again, see [Credit system](../reference/credit-system.md).
- **Credit messages**: Your bot sends you a direct message when it has used 80% of its credits for the month and when it has used all of them. Turn this off if you don't want them.
- **Appearance**: Changes the name and description of your app, which also renames your bot in Discord, and your bot's avatar and banner. Images can be PNG, JPEG, GIF, or WebP up to 5 MB and are saved as soon as you pick them. An avatar first opens a cropper, where you drag, zoom, turn and mirror it. Animated GIFs and WebPs move in Discord. **Pull from Developer Portal** reads the avatar and banner your bot has in Discord, for after you changed them there. A preview next to the settings shows how your bot's profile looks in Discord.
- **Custom status**: Sets the status and activity your bot shows in Discord, like "Playing a game". Without one, your bot shows "🌀 Powered by nuggetguild.com". You can add up to 10 statuses and pick which one is shown. Your bot can also rotate through them every minute. Every activity type except `Custom` can show an optional second line under the activity name. The stream URL is only available for the `Streaming` activity type, where Discord opens it from the `Watch` button on your bot's profile, and it has to be a Twitch or YouTube link. Changes can take a few minutes to show up.
- **Credentials**: Changes your bot's token, for example after you reset it in the [Discord Developer Portal](https://discord.com/developers/applications). The token has to belong to the same Discord app. Saving a token also starts your app again.
- **Collaborators**: Lets other people manage your app. Add them by their Discord username or user ID. If they haven't logged in to Voidlink yet, add them by username and they're added when they first log in, within 7 days. Collaborators can change everything except the collaborators, and they can't delete the app. They can leave the app at the bottom of the settings page. The [free plan](../reference/premium.md) includes 4 collaborators besides you.
- **Delete app**: Deletes the app and everything in it from Voidlink. This can't be undone. Only the owner can delete an app.

## Servers

The `Servers` page lists every server your bot is in. Click on the `...` next to a server and on `Leave server` to make your bot leave it.

The [free plan](../reference/premium.md) doesn't include server profiles. Where they're available, click `Edit server profile` to give your bot its own nickname, avatar, banner, About Me, and name style in that server. The name style is a font, an effect, and colors. Servers show the font, and the bot's profile also shows the effect and colors. A preview shows how the profile looks with your changes. Discord doesn't share the About Me your bot has in a server, so the preview shows its own until you type one. Fields you leave empty stay as they are, and `Reset` changes all of them back to your bot's own profile. Images can be up to 5 MB here. To change the profile from a flow, use the [Edit server profile](../reference/blocks/actions/action_server_profile_edit.md) block.

## Emojis

The `Emojis` page lists your app's custom emojis. See [Emojis](../reference/emojis.md).

## Installing Voidlink

You can install the Voidlink dashboard like an app, so it opens in its own window and starts on your list of apps. In Chrome or Edge on a computer, click the install icon at the end of the address bar. You can also click your avatar in the dashboard and pick `Install Voidlink`, which shows in Chrome, Edge and Safari on iPhone and iPad. In Chrome on Android, open the menu and tap `Install app`. In Safari on iPhone or iPad, tap the share button and then `Add to Home Screen`.

## Approval

Whoever hosts Voidlink can decide that new apps have to be approved. Your app then shows `Waiting for approval`. You can already set it up, but it can't run or send messages yet. It starts by itself once an admin approves it.

An admin can also disable an app. You see the reason in the dashboard, and only an admin can start the app again.
