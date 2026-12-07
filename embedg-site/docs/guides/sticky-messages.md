---
sidebar_position: 3.5
description: "Keep a Discord message at the bottom of a channel. Embed Generator deletes the old copy and posts it again when something new is sent, for rules, instructions, and announcements."
---

# Sticky Messages

A sticky message stays at the bottom of a channel. When something else is sent there, Embed Generator deletes the old copy and posts a new one. Use it for channel rules, instructions, or an announcement nobody should miss.

## Create a Sticky Message

1. Build your message in the editor and save it.
2. Open **Sticky Messages** and pick the saved message and the channel.
3. Give it a name, choose how long it waits between posts, and select **Create**.

The message is posted within a few seconds. A channel can have one sticky message.

It's posted the same way as a scheduled message, so [buttons and select menus](./interactive-components) work, and so do webhooks with your own name and avatar. Changes to the saved message show up the next time it's posted. To post them right away, open the sticky message with **Manage** and select **Save**.

## Wait Between Posts

In a busy channel, moving the message after every single message would be noisy. **Wait between posts** is the least time between two posts, from 5 seconds to 15 minutes. It can take up to 30 seconds to notice a new message in a channel that's been quiet.

## Pause or Delete

Turn **Enabled** off to pause a sticky message. The copy in the channel stays where it is. Deleting the sticky message also deletes that copy. Your saved message isn't touched.

If a sticky message can no longer be posted, for example because the saved message or the channel was deleted, it stops and shows the reason. Fix the problem, then open it and select **Save**.

## What Doesn't Work

- Messages with a poll can't be sticky, because posting them again would lose the votes.
- Forum and media channels have no messages of their own to stay below. Pick one of their posts instead.

## Limits

Every server can have 1 sticky message for free. [Embed Generator Premium](../premium) allows 10, and Ultimate 25.
