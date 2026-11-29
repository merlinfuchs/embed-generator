---
slug: discord-scheduled-messages
title: "Discord scheduled messages: the built-in beta and when you need a bot"
description: Discord is testing scheduled messages for a small, random group of users. How the built-in feature works, why you might not see it, and when a bot like Embed Generator is the better fit.
authors: [merlin]
tags: [discord, scheduling]
---

Yes, Discord has scheduled messages now, but most people can't use them yet. Discord added them on November 9, 2026, as a beta. Only a small, random group of users gets the option, and you can't sign up for it. If you're in the group, you schedule a message from the + button next to the message box.

<!--truncate-->

We build Embed Generator, a website with a bot that also schedules messages. So keep that in mind while reading. Everything about Discord's feature below comes from Discord's own [patch notes](https://discord.com/blog/discord-patch-notes-november-9-2026) and its [Beta Programs FAQ](https://support.discord.com/hc/en-us/articles/42536197426071-Discord-s-Beta-Programs-FAQ), checked on November 29, 2026.

## How to schedule a message in Discord

Click the + button next to the message box, the one you use to attach files. If you're in the beta, you'll see an option to schedule the message and pick a time. It works in DMs and in server channels, and the message goes out from your own account.

## Why you don't see the option

You're not in the beta group. Discord picks users at random. Its FAQ says there's no way to request access and support can't add you. The feature may reach everyone later. It may also change or be removed if the test doesn't go well.

## Where to see or cancel a scheduled message

Discord hasn't published a help article on this yet. Reports from people in the beta put scheduled messages in a Scheduled tab in the Inbox, where they can be sent early, edited, or canceled. If your Inbox has no such tab, you're most likely not in the beta.

## What Discord's built-in scheduling doesn't cover

Discord describes it as sending one message later. Its notes don't mention repeating a message or limits like how many you can schedule.

The message also goes out as a normal message from your account. That means no embeds and no buttons, since Discord doesn't let you send those yourself. It also sits in your account, so the rest of your server's team can't see or change it.

## When a bot is the better fit

For a server, a bot covers the cases Discord's feature leaves out. In [Embed Generator](https://message.style/app/scheduled) you pick a saved message, a channel, and a time. The bot then posts it at that time, whether you're online or not. Everyone with the Manage Webhooks permission in the server can see and change it.

- It can send once, on up to 100 dates, or on a recurring schedule as often as every minute.
- Schedules like every 2 weeks on Monday or the 1st of every month at 12:00 work, and a preview lists the next sends before you save.
- The message can have embeds, buttons, select menus, and your own name and avatar.
- Variables like the server's member count are filled in when it sends.
- Times follow the timezone you pick, including daylight saving time changes.
- A calendar shows every upcoming send of the server.
- It can publish to servers following an announcement channel, or start a new forum post on each run.

Up to 5 scheduled messages per server are free, and one of them can be recurring. Embed Generator Premium, $4.99 a month per server, allows 25, all of them recurring. The [scheduled messages guide](/docs/guides/scheduled-messages) has the details.

## When Discord's built-in scheduling is the better fit

Use Discord's feature if you have it and want to send a DM later. A bot can't post into your DMs. The same goes for a one-off message that should come from you personally, like a reminder in a group chat or a birthday message at midnight.

## Side by side

|                                 | Discord (beta)                   | Embed Generator                       |
| ------------------------------- | -------------------------------- | ------------------------------------- |
| Who can use it                  | A small, random group of users   | Anyone with Manage Webhooks in the server |
| DMs                             | Yes                              | No                                    |
| Server channels                 | Yes                              | Yes                                   |
| Sent as                         | You                              | Any name and avatar you set           |
| Recurring                       | Not mentioned by Discord         | Yes, 1 free, more with Premium        |
| Embeds and buttons              | No                               | Yes                                   |
| Price                           | Part of the Discord app          | 5 per server free, Premium $4.99/month/server |

[Schedule a message](https://message.style/app/scheduled)
