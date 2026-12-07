---
sidebar_position: 4
description: "Full guide to buttons, select menus and actions in Embed Generator: styles, limits, link buttons, role actions and text or saved message responses."
---

# Interactive Components

Interactive Components can be added to your messages to allow users to interact with them. Right now there are two types of Interactive Components: buttons & select menus. Select menus either offer options you write, or let members [pick users, roles or channels](#user-role-and-channel-selects).

Buttons with actions and select menus are only available after logging in and selecting a channel. When sending to a webhook, only link buttons work. The option can be found at the very bottom of the message editor.

![Interactive Components](./interactive-components.webp)

## Buttons

Buttons are the simplest way to make your messages interactive. You can have up to 5 button rows with 5 buttons each which makes for a maximum number of 25 buttons that can be added to a message.

There are different Styles for buttons. The first 4 styles just change the color and appearance of your button, but the last one is special. Use the "Link" button style to make a direct link to a Website or any of the other button styles if you want to respond with a message or assign roles.

A button must have a label which is displayed to the user and can optionally have an emoji which is displayed next to the label. If you want to have a button that is purely there for design purposes but isn't interactive, select the "Disabled" option.

If you have selected the "Link" style you have to input an URL that the button will link to. Otherwise you can add a number of [Actions](#actions) to your button. These are used to respond to interactions or assign roles to the user.

![Interactive Buttons](./interactive-components-buttons.webp)

## Select Menus

Select menus are a bit more complex and work similar to a dropdown menu. You can add up to 5 select menus to your message and each select menu takes the space of one button row (5 buttons).

You can set a "Placeholder" for your select menu which is more or less the equivalent of the label for a button. If you don't set a placeholder a generic text "Make a selection" will be displayed.

Each select menu can have up to 25 options. These options are what your users will be able to select from the dropdown. Each option must have a label and can optionally have a description below the label and an emoji next to it.

Additionally you can add a number of [Actions](#actions). These are used to respond to interactions or assign roles to the user when they select the option.

Discord keeps showing the option a user picked until the message changes. While it's shown, picking that option again does nothing. Turn on "Clear after use" to show the placeholder again after each pick, so the same option can be picked twice in a row. Actions that edit the message clear it anyway.

![Interactive Select Menus](./interactive-components-select.webp)

## User, Role and Channel Selects

These select menus let members pick from your server, so you don't set up any options. Add them like a select menu:

| Select             | Members pick     |
| ------------------ | ---------------- |
| User Select        | Members          |
| Role Select        | Roles            |
| User & Role Select | Members or roles |
| Channel Select     | Channels         |

Each one has a placeholder, "Disabled" and "Clear after use" like other select menus. **Min Choices** and **Max Choices** set how many can be picked. Both are 1 by default, and Max Choices goes up to 25.

The menu has one list of [actions](#actions), which runs on every pick. Use `{{.Selected}}` in a response to mention what was picked and `{{.SelectedIDs}}` for the IDs, both separated by spaces. For example, `{{.User.Mention}} picked {{.Selected}}`. The [Show Form](./forms) action opens a form, but the picks aren't passed on to it.

Role actions always give or take the role you choose in the action, not the role a member picked. Members can pick any role of the server in a Role Select, including staff roles.

## Actions

Actions define what happens when a user interacts with your components or runs one of your [custom commands](./custom-commands).

You can add up to 3 actions to each button or select menu for free, 10 with [Embed Generator Premium](../premium) and 15 with Ultimate.

### Text Response

This action will create a simple text response. You can select if the message should be visible to everyone in the channel (select "Public") or only to the that has interacted with the component or has ran the command.

You can also select where the message should be send. By default a new message will be created in the channel where the user has interacted with the components or ran the command, but you can also select to send a direct message to the user or even edit the message.

With "Other Channel", which needs [Embed Generator Premium](../premium), the message is sent to a channel of your choice instead, for example to post a report in a staff channel when someone clicks a button. The bot sends this message, so it needs permission to send messages in that channel. You need the Manage Webhooks permission in your server's role settings to use it. See [Channel Permissions](./channel-permissions#actions-that-send-to-other-channels) if channels are greyed out.

![Action Text Response](./actions-text-response.webp)

### Saved Message Response

This action will create a response message from a saved message.

You can create a saved message by creating a message in the editor and the going to your [Saved Messages](https://message.style/app/messages), setting a name and clicking on "Save Message". Make sure to select the server at the top where you want to be able to use the saved message in a response!

Once you have selected the message that you want to respond with you can select if you want to create a public response and how the message should be send. This works the same as for text responses above.

![Action Saved Message Response](./actions-saved-response.webp)

### Message Response

This action replies with a message that you build right in the action, so you don't need a saved message for it. It can have embeds, link buttons or a Components V2 layout, but no buttons with actions or select menus. It needs [Embed Generator Premium](../premium). Who sees the reply and where it's sent work the same as for text responses above.

#### Permissions of Saved Message Actions

Someone else can change a saved message after you used it in an action. So the role actions of a saved message, and its actions that send to another channel, need two people to be allowed to do them. One is whoever saved the action that uses the saved message. The other is whoever last changed the saved message's actions or buttons. The same goes for a saved message that leads to another saved message.

A saved message that was last saved before this check was added has to be saved again by someone who may manage the role. Messages sent from it after this check was added and before it was saved again keep failing, so send them again.

### Add, Remove, or Toggle Roles

These actions let you assign roles to the user that has interacted with the components or ran the command.

Embed Generator will only be able to assign roles that they have the necessary permissions for. Make sure that the "Embed Generator" role is above all the roles that you want Embed Generator to assign and make sure it has "Manage Roles" permissions.  
If you have a [Custom Bot](./custom-bots) configured make sure it also has the necessary permissions.

By default Embed Generator will send a text response to the user to indicate that a role has been addeed or removed. If you don't want to have custom response instead unselect the "Default Response" options.

![Actions Assign Roles](./actions-assign-roles.webp)

#### Give a Role to Someone Else

A role action can also act on another member. Pick who under **Member** in the action:

- In a User Select or User & Role Select, pick **Who was picked** to change the role for the members picked in it. Roles picked in a User & Role Select are skipped.
- In a [custom command](./custom-commands), pick one of its User arguments to change the role for the member given there.
- In a [form](./forms), pick one of its User Select or User & Role Select fields. If the field isn't required and was left empty, the action is skipped.

One action can change the role for up to 10 members at a time. The default response then says who got or lost the role.

The role action needs a [Check Conditions](#check-conditions) action above it that requires a permission or role. Without one, anyone who can use the component, command, or form could change the role for other members. A **Ranks Below Whoever Uses It** condition on the same member counts too. In a custom command, permissions under [Who can use it](./custom-commands#who-can-use-a-command) work too.

### Check Conditions

This action stops the actions after it unless every one of its conditions passes. Add up to 10 under **Conditions**. Most of them check whoever used the component, command, or form, or the member you pick under **Member**, like the User argument of a custom command:

- **Has Permissions**: the member has all of the permissions.
- **Has All Roles**: the member has every one of the roles.
- **Has None of the Roles**: the member has none of the roles, like a Verify button that only works for members without the Verified role.
- **Isn't Whoever Uses It**: the member picked isn't the one who used it, so a /warn command can't be used on yourself.
- **Ranks Below Whoever Uses It**: the highest role of whoever used it is above the member's. The server owner ranks above everyone. Needs Embed Generator Premium.
- **Text Matches**: compares a text with [variables](./variables), like `{{.Channel.ID}}`, to a value. Case and spaces at either end don't matter. Needs Embed Generator Premium.

When a check fails, the bot replies with why, only visible to whoever used it. Turn off **Default Response** to write your own reply instead.

Check Conditions replaces the Check Permissions action. Existing Check Permissions actions keep working. Switch one to Check Conditions to add more checks, and its required permissions and roles become conditions.
