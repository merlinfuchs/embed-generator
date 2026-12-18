---
sidebar_position: 4
description: Build Discord Components V2 messages with sections, separators, media galleries and thumbnails in the Embed Generator editor. How to enable it and what each component does.
---

# Components V2

For an overview of what you can build with it, see [Discord Components V2 Builder](/features/components-v2).

Components V2 is Discord's newer message layout system. Instead of one text block plus embeds, a message is built from layout components you stack and nest, which gives you much more control over how it looks. Embed Generator supports it in the editor with a live preview.

Components V2 replaces regular embeds. A message uses one or the other, not both. For the same reason a Components V2 message can't have a [poll](./polls).

![Components V2 Example](./components-v2.webp)

## What you can build with it

- **Container**: a box with an optional accent color on the left, similar to an embed, that holds other components.
- **Section**: a block of text with an accessory on the right. The accessory is a thumbnail image, a button or an overflow menu. A thumbnail can be large, medium or small. Large and medium can shrink on narrow screens to leave room for the text, or keep their size.
- **Text display**: a paragraph of markdown text. Use several to structure longer messages.
- **Separator**: a horizontal divider with adjustable spacing to break the message into parts.
- **Media gallery**: up to ten images or videos shown as a grid.
- **File**: an attached file shown inline.
- **Collapsible**: up to ten items that members open and close. Each item has a label, an optional description and its own components. Turn on **Open by Default** to have an item start open. A collapsible can sit at the top of the message or in a container, but not inside another collapsible.
- **Action rows**: buttons and select menus, the same [interactive components](../guides/interactive-components) you know from regular messages.
- **Overflow menu**: a "..." button that opens a list of up to eight items. Each item runs [actions](../guides/interactive-components#actions) like a button does, or opens a link. Set an item's style to Red for actions like a ban. Put items in groups to split the list, and give a group a heading if you like. Click **Add Overflow Menu** in an action row with buttons, or pick it as a section's accessory. An overflow menu can't share a row with a select menu.

A typical announcement is a container with a section for the headline and a thumbnail, a separator, a text display with the details, and an action row with a button.

## Enable Components V2

To enable Components V2, switch from "Embeds V1" to "Components V2" with the toggle above the username field in the editor. This removes the content, embeds and poll from the editor. Components are kept.

![Enable Components V2](./components-v2-enable.webp)

To go back, switch the toggle to "Embeds V1". This removes everything except the button and select menu rows that aren't inside a container.

## Things to know

- Components V2 messages can be sent through webhooks and through the bot. Buttons with actions and select menus need the bot, so pick a channel instead of a webhook for those.
- Saved messages, scheduled messages and custom command responses all work with Components V2.
- Older Discord clients may render these messages slightly differently, so check the preview on mobile and desktop for important posts.
