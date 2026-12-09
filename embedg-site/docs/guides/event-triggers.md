---
sidebar_position: 3.6
description: "Send a welcome message when someone joins your Discord server, or a goodbye message when they leave, with Embed Generator's event triggers and your custom bot."
---

# Event Triggers

An event trigger sends a saved message to a channel when something happens in your server. Right now that's a member joining or leaving, so you can welcome new members or say goodbye.

Event triggers need [Premium](../premium) and a [custom bot](./custom-bots). Discord only tells bots about members joining and leaving when they have the Server Members Intent, which the Embed Generator bot doesn't have, so your custom bot sends these messages.

## Turn On the Server Members Intent

1. Open the [Discord Developer Portal](https://discord.com/developers/applications) and select the application of your custom bot.
2. Go to **Bot** and scroll to **Privileged Gateway Intents**.
3. Turn on **Server Members Intent** and save.

Embed Generator checks this when you save an event trigger.

## Create an Event Trigger

1. Build your message in the editor and save it.
2. Open **Event Triggers** under Server.
3. Give it a name, pick **Member joins** or **Member leaves**, the saved message and the channel, then select **Create**.

It's sent the same way as a scheduled message, so [buttons and select menus](./interactive-components) work too.

## Mention the Member

Put [variables](./variables) in the saved message to fill in who joined or left:

| Variable              | What it shows                                               |
| --------------------- | ----------------------------------------------------------- |
| `{{ .User.Mention }}` | Mentions the member.                                        |
| `{{ .User.Name }}`    | Their display name.                                         |
| `{{ .User.AvatarURL }}` | Their avatar, for an embed thumbnail or image.            |
| `{{ .Server.Name }}`  | The name of the server.                                     |
| `{{ .Server.MemberCount }}` | How many members the server has, roughly.             |

`.Member`, with their nickname and roles, is only there when someone joins. When they leave, use `.User`.

## Pause or Delete

Turn **Enabled** off to pause an event trigger. Deleting it doesn't touch your saved message.

If an event trigger can't send anymore, for example because the channel was deleted or the Server Members Intent was turned off, it stops and shows the reason. Fix the problem, then open it and select **Save**.

When a lot of members join at once, like in a raid, some of them may not get a message.
