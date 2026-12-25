---
sidebar_position: 5
description: Free Discord tools from Embed Generator, a colored text generator using ANSI codes, a timestamp generator, embed links for sharing rich embeds, a snowflake decoder, and a webhook info lookup.
---

# Tools

Besides the message editor, Embed Generator has a few small free tools. None of them need an account.

## Colored Text Generator

Discord renders ANSI color codes inside code blocks. The [Colored Text Generator](https://message.style/app/tools/colored-text) lets you type your text, pick foreground and background colors per word, and copy the result as a code block you can paste into any Discord message.

## Timestamp Generator

A Discord timestamp shows the same moment in each reader's own timezone and language. The [Timestamp Generator](https://message.style/app/tools/timestamps) lets you pick a date, time and timezone, see how every format looks, and copy the code for the one you want. It also has the relative format, like "in 3 hours", which keeps counting without anyone editing the message.

## Embed Links

[Embed Links](https://message.style/app/tools/embed-links) turn a title, description, image and color into a URL. When that URL is posted in Discord, it unfurls into an embed, so you can share a rich preview without a webhook or bot. Only a subset of embed fields is supported, since Discord builds the preview from the page's meta tags. Links can't lead to known phishing sites or go through link shorteners like tinyurl.com, since a shortener hides where a link goes.

Turning on **Custom Component** replaces that preview in Discord with a Components V2 layout: markdown text, images, galleries, separators, collapsibles, link buttons and overflow menus. Buttons and overflow menu items can only open links, since a link preview can't run actions. The fields above stay as the fallback for everywhere else and for Discord clients that can't render it. The layout ends with a small "Link preview from message.style" line. It's left out of links you create while logged in, once you've bought Premium, Ultimate, or the [one-time removal](https://message.style/premium/embed-links).

## Snowflake Decoder

Every Discord ID holds the time it was created. Paste a user, server, channel, role or message ID into the [Snowflake Decoder](https://message.style/app/tools/snowflake) to see when it was made, and turn a date back into the first ID from that time. To copy an ID in Discord, turn on Developer Mode under Settings, then Advanced, and right-click what you want. Everything is decoded in your browser.

## Webhook Info

Paste any Discord webhook URL into [Webhook Info](https://message.style/app/tools/webhook-info) to see the webhook's name, avatar and who created it. Handy when you find an old URL and don't remember what it was for.
