---
sidebar_position: 6
description: "How to create custom slash commands for your Discord server with Embed Generator: set up your bot, add a command, arguments, and actions, and the current limits."
sidebar_class_name: sidebar-premium
---

# Custom Commands

<span className="premium-badge">Premium</span>

Custom Commands allow you to add your own commands to your Custom Bot, which can be used by members of your server by typing `/`. They can have arguments, respond with messages, or assign roles to members.

This feature is only available to [Embed Generator Premium](../premium) subscribers.

## Setting Up Your Custom Bot

Before you can create Custom Commands, you have to set up your Custom Bot. [Follow the guide](./custom-bots) for that first before continuing here!

## Creating Your First Command

To create your first Custom Command, go to the [Commands page](https://message.style/app/commands) and click on "New Command". If your server doesn't have any commands yet, the form is already open.

You can input a name and description for your command. The name is used by your members to run the command (e.g. `/my-command`), and the description is displayed below the name.

After you decide on a name and description for your command, you can now add actions to it by clicking on "Add Action". These actions define what happens when a user runs the command. There are different types of actions for creating text responses, responding with saved messages, or assigning roles. See [Interactive Components](./interactive-components#actions) for more information.

![First Custom Commands](./custom-commands-first.webp)

Once you are happy with your command, you can click on "Create Command" to save it. You will notice that your command is not yet available on your server. To change that you have to click on "Deploy Commands" at the bottom right.

## Who Can Use a Command

Everyone in your server can use a command unless you pick permissions under "Who can use it". Members then need all of the picked permissions to see and use the command. For example, pick Manage Roles for a command that gives roles to other members.

Commands that start with the same word, like `/mod ban` and `/mod kick`, need the same permissions, because Discord only has one setting for all of them. Deploying fails until they match.

You can still allow more roles, members, or channels in Discord under Server Settings, Integrations, then your bot. Changes to who can use a command show up in Discord after you deploy your commands again.

## Caveats & Limitations

### Command Names

There are a few limitations for command names. If clicking on the "Deploy Commands" button fails, it's likely that you have invalid command names.

First of all, commands can only contain Latin characters and must not be longer than 100 characters.

Embed Generator supports 3 levels of commands: root commands, sub command groups, and sub commands.
You can create sub command groups & sub commands by adding a space to your command name (e.g. `/info user`) and you can have multiple sub commands on the same root command or sub command group (e.g. `/info user` + `/info server`). What you can't do is have the root command as its own command and additionally a sub command (e.g. `/info` + `/info user`).

### Command Arguments

You can add arguments to your Custom Commands which your members must fill out when they are running the command. These arguments can be used as [message variables](./variables) in your response messages. A role action can also give a role to the member in a User argument, see [Give a Role to Someone Else](./interactive-components#give-a-role-to-someone-else).

### Command Actions

A command can run up to 10 actions with Premium and 15 with Ultimate.
