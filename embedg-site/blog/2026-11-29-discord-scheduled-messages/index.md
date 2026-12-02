---
slug: discord-scheduled-messages
title: How to schedule a message on Discord, with or without the beta
description: Discord is testing scheduled messages with a small, random group of users. Here's how to use them if you have them, and when a bot like Embed Generator fits better.
authors: [merlin]
tags: [discord, scheduling]
---

If you're in Discord's beta, click the + button next to the message box and pick a time to send the message. Most people don't have that option yet. Discord added scheduled messages on November 9, 2026, as a beta for a small, random group of users, and you can't sign up for it.

<!--truncate-->

We build Embed Generator, which also schedules messages, so keep that in mind while reading. Our facts about Discord's feature come from its [patch notes](https://discord.com/blog/discord-patch-notes-november-9-2026) and its [Beta Programs FAQ](https://support.discord.com/hc/en-us/articles/42536197426071-Discord-s-Beta-Programs-FAQ), checked on November 29, 2026. Where something comes from elsewhere, we say so.

## How to schedule a message in Discord

Click the + button next to the message box, the one you use to attach files. If you're in the beta, it has an option to send the message later at a time you pick. That works in DMs and in server channels. The message goes out from your own account.

## Why you don't see the option

You're not in the beta group. Discord picks users at random. Its FAQ says there's no way to request access and support can't add you. The feature may reach everyone later. It may also change or be removed if the test doesn't go well.

## Where to see or cancel a scheduled message

Discord hasn't published a help article on this yet. Guides by people in the beta put scheduled messages in a Scheduled tab in the Inbox. There you can send one early, edit it, or cancel it. If your Inbox has no such tab, you're most likely not in the beta.

## What Discord's built-in scheduling doesn't cover

Discord describes it as sending one message later. Its notes don't mention recurring messages or limits like how many you can schedule.

The message is a normal one from your account. Discord doesn't let you send embeds or buttons yourself, and a scheduled message is no exception. It also stays in your account. The rest of your server's team can't see or change it.

## When a bot is the better fit

Server announcements, rules posts, and weekly reminders often need more than one plain message. In [Embed Generator](https://message.style/app/scheduled) you pick a saved message, a channel, and a time. The bot posts it then, whether you're online or not. Everyone with the Manage Webhooks permission in the server can see and change it.

- Sends once, on up to 100 dates, or on a recurring schedule as often as every minute.
- Handles schedules like every 2 weeks on Monday or the 1st of every month at 12:00.
- Lists the next sends before you save, so you can check the schedule.
- Posts embeds, buttons, and select menus with the name and avatar you set.
- Fills in variables like the server's member count when it sends.
- Keeps times in your timezone, also when daylight saving time starts or ends.
- Shows every upcoming send of the server in a calendar.
- Publishes in announcement channels, or starts a new forum post on each run.

Up to 5 scheduled messages per server are free, and one of them can be recurring. The free plan needs no payment details. Embed Generator Premium costs $4.99 a month per server and allows 25, all of them recurring. You can cancel it any time. The [scheduled messages guide](/docs/guides/scheduled-messages) has the details.

## When Discord's built-in scheduling is the better fit

If you have the beta, use it for a DM you want to send later. A bot can't post into your DMs. It's also the better pick for a one-off message that should come from you personally, like a reminder in a group chat or a birthday message at midnight.

## Side by side

|                    | Discord (beta)                 | Embed Generator                          |
| ------------------ | ------------------------------ | ---------------------------------------- |
| Who can use it     | A small, random group of users | Anyone with Manage Webhooks in the server |
| DMs                | Yes                            | No                                       |
| Server channels    | Yes                            | Yes                                      |
| Sent as            | You                            | Any name and avatar you set              |
| Recurring          | Not mentioned by Discord       | 1 free per server, more with Premium     |
| Embeds and buttons | No                             | Yes                                      |
| Price              | Part of the Discord app        | 5 per server free, Premium $4.99 a month per server |

[Schedule a message in Embed Generator](https://message.style/app/scheduled)
