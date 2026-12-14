---
sidebar_position: 5
description: "Step by step: create a Discord application, add the bot to Embed Generator, invite it, set the interaction endpoint, and set a custom status. Needed for replies from your own bot and for custom commands."
sidebar_class_name: sidebar-premium
---

# Custom Bots

<span className="premium-badge">Premium</span>

Custom Bots allow you to change the username and avatar for interactive component responses and make it appear in your member list.

This feature is only available to [Embed Generator Premium](../premium) subscribers.

If you only want a different name and avatar on the bot in your server, the [bot profile](../features/custom-branding#bot-profile) is quicker. You don't need to create a bot for it.

## Adding Your Custom Bot

Adding a Custom Bot to Embed Generator is pretty easy and usually only takes a few minutes.

### Create a Discord Application

You first have to create an Application in the [Discord Developer Portal](https://discord.com/developers/applications), which can then be added to Embed Generator.

Click on "New Application" and give your Application a name. This is the username that will later be visible to your members. You will now see a page where you can change the Icon of your application. This is the avatar that will later be visible to your members. You can also give your Application a description, which will be visible on the user profile of your Custom Bot.

Once you are happy with the appearance of your Custom Bot, continue by clicking on "Bot" on the left side of the screen. Here you can grab the token for your Application by clicking on "Reset Token". Once you have the token, you are done on the Discord Developer Portal, and you can go back to the [Bot Profile tab of Server Settings](https://message.style/app/settings/bot-profile) on message.style and click "Use your own bot instead".

![Custom Bot Developer Portal](./custom-bots-devportal.webp)

### Adding The Custom Bot

You will now be prompted to input your Bot Token. This is the token you got from the Discord Developer Portal in the previous step. Once you paste in your token and click on "Save" your Custom Bot should appear.

You will see a few tasks that have to be done before your Custom Bot can be used.

### Inviting The Custom Bot

First, you have to invite the Custom Bot to your Discord server. You can easily do that by clicking on the "Invite Bot" button. Make sure to keep the "Manage Webhooks", "Manage Roles" and "Manage Messages" permissions selected for your Custom Bot to work properly. It needs "Manage Messages" to publish scheduled messages in announcement channels.

### Setting The Interaction Endpoint

For your Custom Bot to be able to respond to your [Custom Commands](./custom-commands) and [Interactive Components](./interactive-components), you must configure the Interaction Endpoint in the Discord Developer Portal.

Copy the URL shown under "Interaction Endpoint" and click on the "Open Developer Portal" button. Once you are on the Discord Developer Portal, scroll down a bit, paste the URL into the Interaction Endpoint URL field, and click on "Save Changes".

The last check in the list turns green the first time someone uses a button, select menu, or command of your Custom Bot. Once all of this is done, your Custom Bot should work and will be used to respond to Custom Commands and interactive components on all messages that are **created after adding the Custom Bot**.

### Setting a Custom Status

For even more customizability, you can set a Custom Status for your Custom Bot. You can select a status (e.g. online or Do Not Disturb) and set a status message that will appear in the member list on your server.

![Configure Custom Bot](./custom-bots-configure.webp)

### Changing The Custom Bot

To use a different bot later, click on "Change Token" at the bottom of the Custom Bot section.

## Caveats & Limitations

- You have to keep the Embed Generator bot on your server even if you have a Custom Bot configured
- Once you add a Custom Bot, you won't be able to update messages that were created before adding the Custom Bot
- Responses to [Interactive Components](./interactive-components) will only use the Custom Bot if they have been created after the Custom Bot has been added
- If your server's Premium ends, the Custom Bot keeps working for 7 days and is then paused. Its buttons, select menus, and commands tell members that it's paused. It starts again on its own when you renew, with the same settings
