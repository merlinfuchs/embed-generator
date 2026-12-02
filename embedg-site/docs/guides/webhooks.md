---
sidebar_position: 2
description: How to send a Discord message with a webhook using Embed Generator. Create the webhook in Discord, paste the URL into the editor, design the embed and send. No bot, no code.
---

# Sending Messages with Webhooks

A Discord webhook is a URL that anyone can post messages to. Discord creates it for a specific channel, and Embed Generator uses it to deliver the message you built in the editor. Webhooks are the quickest way to send an embed: no bot invite, no login required.

For editing sent messages, posting to threads and sending from code, see [Discord Webhook Sender](/features/discord-webhooks).

## Create a webhook in Discord

You need the **Manage Webhooks** permission in the channel.

1. Open the channel settings, or the server settings.
2. Go to **Integrations** and then **Webhooks**.
3. Click **New Webhook**. Give it a name and avatar if you like, these are the defaults that Embed Generator can override per message.
4. Click **Copy Webhook URL**.

**Anyone with the URL can post to that channel.** Treat it like a password, and delete the webhook in Discord if it ever leaks.

## Send a message with Embed Generator

1. Open the [editor](https://message.style/app/editor).
2. At the top, choose **Webhook** as the target and paste the URL.
3. Build your message: content, embeds, images, or a [Components V2](../features/components-v2) layout. Optionally set a username and avatar for this message.
4. Click **Send Message**.

The message appears in the channel right away. Sending the same message again edits nothing, it posts a new one.

## What webhooks can and can't do

Webhooks can send content, embeds, files, link buttons and Components V2 layouts, with a custom name and avatar per message.

Webhooks can't handle clicks. Buttons that hand out roles, select menus and slash commands need the Embed Generator bot on your server, because something has to receive the interaction. Log in, invite the bot, and pick a channel as the target instead of a webhook to use [interactive components](./interactive-components). [Webhook or Channel?](./send-modes.md) compares both ways of sending.

## Send to Fluxer

[Fluxer](https://fluxer.app) webhooks take the same messages as Discord's, so you can paste a Fluxer webhook URL as the target too. Fluxer has no components or threads yet, see [Fluxer](../features/fluxer) for what works there.

## Inspect a webhook URL

If you have a webhook URL and don't know where it came from, paste it into the [Webhook Info tool](https://message.style/app/tools/webhook-info). It shows the webhook's name, avatar and who created it. It works for Fluxer webhooks as well.

## See every webhook in your server

The **Webhooks** tab of [Server Settings](https://message.style/app/settings/webhooks) lists the webhooks in your server's channels and who created them. Webhooks a bot created are grouped under that bot, so a bot with hundreds of them shows 5 until you open the rest. Only the server owner and administrators can see the tab.

The list fills in once the Embed Generator bot sees your webhooks. That happens the first time any webhook in the server is created, edited, or deleted, or when you send through the bot. Deleted webhooks stay in the list for a year. Turn on **Show deleted** to see them.

The tab doesn't show webhook URLs. Copy those in Discord under **Edit Channel > Integrations > Webhooks**.

## Find out who sent a webhook message

Right-click a message in Discord and pick **Apps > Who Sent This**. Only you see the answer.

If the message was sent through the Embed Generator bot, the answer names who sent it and who last edited it. It goes back as far as the [Audit Log](./server-access.md#audit-log), 7 days or 30 days with Premium. For older messages it only says they came through Embed Generator.

For any other webhook, the answer names the webhook and who created it. That includes messages sent by pasting a webhook URL into the editor.

Members with Manage Messages or Manage Webhooks can use it. Discord only shows it to members with Manage Messages at first. Change that in Discord's server settings under **Integrations > Embed Generator**.
