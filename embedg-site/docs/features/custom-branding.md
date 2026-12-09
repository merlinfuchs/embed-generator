---
sidebar_position: 2
description: Send Discord messages with any username and avatar. Set them per message in the editor when sending through a webhook, and give the bot your own name and avatar in your server with Premium.
---

# Custom Branding

Embed Generator lets you change the username and avatar of the messages you send. Set both at the top of the editor and the message shows up in Discord under that name with that picture, with the small **App** badge next to it.

This works for every message sent through a webhook. Each message can use a different name and avatar, so one webhook can post as "Mod Team" today and "Event Bot" tomorrow.

Replies to buttons, select menus, forms, and commands like /embed come from the Embed Generator bot instead. To brand those too, give the bot its own profile in your server.

## Bot profile

<span className="premium-badge">Premium</span>

With Embed Generator Premium you can change the bot's name, avatar, banner, and bio in your server. Open the **Bot Profile** tab of [Server Settings](https://message.style/app/settings/bot-profile), fill in what you want to change, and click Save. Members see the new profile on the bot's replies and in the member list. Other servers keep the normal Embed Generator profile.

Leave a field empty to keep Embed Generator's own. Reset to default puts everything back.

A few things stay the same. Discord still shows the name Embed Generator above the bot's commands when members type `/`. Messages sent through webhooks keep the name and avatar you set in the editor. If the server's Premium ends, the profile goes back to the default.

Changing the profile needs the Change Nickname permission for the bot, which most servers give to everyone. Discord also limits how often a bot's profile can change, so you can save it twice a minute.

## Bot profile or custom bot

The bot profile changes Embed Generator itself, only in your server. A [custom bot](./white-label) is a second bot you create in the Discord Developer Portal, with your name and avatar in every server. You need one for custom commands.

You can use both. With a custom bot, buttons, select menus, and custom commands reply as your bot. Embed Generator stays in your server for its own commands like /embed and in the member list, and the bot profile keeps applying to it there.

![Custom Branding Feature Preview](./custom-branding-feature.webp)

![Custom Branding Preview](./custom-branding-preview.webp)
