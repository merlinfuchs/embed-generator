---
sidebar_position: 9.5
description: Choose who can use Embed Generator for your server, by permission, role, or member, in the Access section of Server Settings.
---

# Server Access

By default, anyone with the **Manage Webhooks** permission in a channel can use Embed Generator for your server. They can send in that channel and see and change the server's saved messages, scheduled messages, forms, and custom bot.

You can change that in the **Access** section of the [Server Settings](https://message.style/app/settings) page. Only the server owner and administrators can change it. Everyone with access can see who else has it.

The server owner and administrators always have access. On top of them you can give access by one permission, and to up to 5 roles and members.

For the permission, pick Manage Webhooks, Manage Messages, or Manage Server. Members with Manage Webhooks can send in the channels where they have it, like before. Members with Manage Messages or Manage Server can send in the channels where they can view and send messages. Pick Administrator if only administrators and the roles and members you add should have access.

Roles and members you add get access whatever their permissions. They can also send in the channels where they can view and send messages. To add a member, paste their user ID. Turn on **Developer Mode** under **User Settings > Advanced** in Discord, then right-click the member and pick **Copy User ID**. You can't give access to @everyone.

Changes can take up to a minute to apply.

/embed follows these settings too. Members without access get a reply that they can't use it, even if Discord shows them the command. Discord only shows /embed to members with Manage Webhooks. To let roles or members you added use it, allow the command for them under **Server Settings > Integrations > Embed Generator** in Discord.

Buttons and select menus that hand out roles or send to another channel still check the Discord permissions of whoever saved them. Access in Embed Generator doesn't let anyone give out a role they couldn't give out on Discord. See [Channel Permissions](./channel-permissions.md) for those.

The bot itself still needs View Channel and Manage Webhooks in every channel you send to.
