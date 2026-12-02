---
sidebar_position: 9.5
description: Choose who can use Embed Generator for your server, by permission, role, or member, and see what they did in the Audit Log.
---

# Server Access

By default, anyone with the **Manage Webhooks** permission in a channel can use Embed Generator for your server. They can send in that channel and see and change the server's saved messages, scheduled messages, forms, and custom bot.

You can change that in the **Access** tab of [Server Settings](https://message.style/app/settings/access). Only the server owner and administrators can change it. Everyone with access can see who else has it.

The server owner and administrators always have access. On top of them you can give access by one permission, and to up to 5 roles and members.

For the permission, pick Manage Webhooks, Manage Messages, or Manage Server. Members with Manage Webhooks can send in the channels where they have it, like before. Members with Manage Messages or Manage Server can send in the channels where they can view and send messages. Pick Administrator if only administrators and the roles and members you add should have access.

Roles and members you add get access whatever their permissions. They can also send in the channels where they can view and send messages. To add a member, paste their user ID. Turn on **Developer Mode** under **User Settings > Advanced** in Discord, then right-click the member and pick **Copy User ID**. You can't give access to @everyone.

Changes can take up to a minute to apply.

/embed follows these settings too. Members without access get a reply that they can't use it, even if Discord shows them the command. Discord only shows /embed to members with Manage Webhooks. To let roles or members you added use it, allow the command for them under **Server Settings > Integrations > Embed Generator** in Discord.

Buttons and select menus that hand out roles or send to another channel still check the Discord permissions of whoever saved them. Access in Embed Generator doesn't let anyone give out a role they couldn't give out on Discord. See [Channel Permissions](./channel-permissions.md) for those.

The bot itself still needs View Channel and Manage Webhooks in every channel you send to.

## Audit Log

The **Audit Log** tab of [Server Settings](https://message.style/app/settings/audit-log) shows what people did with Embed Generator in your server. It lists messages sent and edited from the editor, with /embed, and by scheduled messages. It also lists changes to saved messages, scheduled messages, forms, commands, the custom bot, and access. Webhooks created or deleted in Discord show up too, including ones other bots made. The webhooks Embed Generator creates to send your messages are left out.

Only the server owner and administrators can see it. It shows the last 7 days, or 30 days with Embed Generator Premium or Ultimate. It never stores what the messages said.

People who never logged in to Embed Generator, like members who only used /embed, show up by their user ID. Click the ID to see who it is. Deleted webhooks don't show who deleted them, since Discord doesn't say.
