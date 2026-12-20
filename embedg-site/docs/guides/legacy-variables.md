---
sidebar_position: 7.5
description: "The old double-brace variables of Embed Generator, like {{ .Interaction.User.Mention }}, with loops, if-else and dates. They keep working in messages, commands and forms made before single-brace variables."
---

# Legacy variables

Messages, custom commands, and forms made before single-brace variables use variables in double braces, like `{{ .Interaction.User.Mention }}`. They keep working as they are. New messages use [single-brace variables](./variables) like `{user.mention}` instead. This page describes the old syntax for messages that still have it.

When a message, command, or form only uses plain variables like `{{ .Interaction.User.Mention }}`, the editor shows a Convert button above it. Converting switches it to single-brace variables, and it sends the same as before. Messages that use `if`, `range`, or functions keep the old syntax and don't get the button. So do messages with a few variables that show differently in the new syntax, like `.Member.JoinedAt`.

Put `{{ .VariableName }}` where the value should appear. For example, `{{ .Interaction.User.Mention }}` in the reply to a command mentions the member who used it. Each variable name starts with a dot (`.`).

![Variables in a button's reply](./variables-button.webp)

## List of variables

`.User` is short for `.Interaction.User`.

| Variable                         | Type                                      | Description                                                                                                                                                                                                                             |
| -------------------------------- | ----------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| .Interaction.User                | text                                      | Mention the user that has used the command or interactive component.                                                                                                                                                                    |
| .Interaction.User.ID             | text                                      | The ID of the user that has used the command or interactive component.                                                                                                                                                                  |
| .Interaction.User.Name           | text                                      | The display name or username of the user that has used the command or interactive component.                                                                                                                                            |
| .Interaction.User.Username       | text                                      | The username of the user that has used the command or interactive component.                                                                                                                                                            |
| .Interaction.User.Discriminator  | text                                      | The discriminator of the user that has used the command or interactive component.                                                                                                                                                       |
| .Interaction.User.Avatar         | text                                      | The avatar hash of the user that has used the command or interactive component.                                                                                                                                                         |
| .Interaction.User.AvatarURL      | text                                      | The avatar URL of the user that has used the command or interactive component.                                                                                                                                                          |
| .Interaction.User.GlobalName     | text                                      | The display name of the user that has used the command or interactive component.                                                                                                                                                        |
| .Interaction.User.Mention        | text                                      | Mention the user that has used the command or interactive component.                                                                                                                                                                    |
| .Server                          | text                                      | The name of the server where the command or interactive component has been used.                                                                                                                                                        |
| .Server.ID                       | text                                      | The ID of the server where the command or interactive component has been used.                                                                                                                                                          |
| .Server.Name                     | text                                      | The name of the server where the command or interactive component has been used.                                                                                                                                                        |
| .Server.Description              | text                                      | The description of the server where the command or interactive component has been used.                                                                                                                                                 |
| .Server.Icon                     | text                                      | The icon hash of the server where the command or interactive component has been used.                                                                                                                                                   |
| .Server.IconURL                  | text                                      | The icon URL of the server where the command or interactive component has been used.                                                                                                                                                    |
| .Server.Banner                   | text                                      | The banner hash of the server where the command or interactive component has been used.                                                                                                                                                 |
| .Server.BannerURL                | text                                      | The banner URL of the server where the command or interactive component has been used.                                                                                                                                                  |
| .Server.MemberCount              | text                                      | The approximate member count of the server where the command or interactive component has been used. (might be inaccurate)                                                                                                              |
| .Server.BoostCount               | text                                      | The boost count of the server where the command or interactive component has been used.                                                                                                                                                 |
| .Server.BoostLevel               | text                                      | The boost level of the server where the command or interactive component has been used.                                                                                                                                                 |
| .Channel                         | text                                      | Mention the channel where the command or interactive component has been used.                                                                                                                                                           |
| .Channel.ID                      | text                                      | The ID of the channel where the command or interactive component has been used.                                                                                                                                                         |
| .Channel.Name                    | text                                      | The name of the channel where the command or interactive component has been used.                                                                                                                                                       |
| .Channel.Mention                 | text                                      | Mention the channel where the command or interactive component has been used.                                                                                                                                                           |
| .Channel.Topic                   | text                                      | The topic of the channel where the command or interactive component has been used.                                                                                                                                                      |
| .Interaction.Command             | text                                      | Mention the command that was used.                                                                                                                                                                                                      |
| .Interaction.Command.ID          | text                                      | The ID of the command that was used.                                                                                                                                                                                                    |
| .Interaction.Command.Name        | text                                      | The name of the command that was used.                                                                                                                                                                                                  |
| .Interaction.Command.Args.my_arg | text / user / channel / role / attachment | The value of one of the command arguments. Replace `my_arg` with the name of the argument. Depending on the type of the command argument this might have sub variables like `.Interaction.Command.Args.my_arg.ID` for the ID of a user. |
| .Form.my_field                   | text                                      | What a member typed into a field of a form, the mentions of what they picked in a user, role or channel select, the labels of the options they picked, Yes or No for a checkbox, or links to the files they uploaded. Only available in the actions of a form. Replace `my_field` with the variable name of the field. See the [forms guide](./forms). |
| .FormIDs.my_field                | text                                      | The IDs of what a member picked in a user, role or channel select of a form, the values of the options they picked, or true or false for a checkbox. Only available in the actions of a form. |
| .Selected | text | The mentions of what a member picked in a user, role, user & role or channel select, separated by spaces. Only available in the actions of those [select menus](./interactive-components#user-role-and-channel-selects). |
| .SelectedIDs | text | The IDs of what a member picked in one of those select menus, separated by spaces. |

## Advanced usage

The old variables are [Go templates](https://pkg.go.dev/text/template), which can do more than fill in variables. They have if statements, loops, and more. Below are a few examples. The Go template documentation has the rest.

### Loop example

List the roles of the member who used the custom command or interactive component:

```go
{{ range .Interaction.User.Roles -}}
   {{- .Mention -}}
{{- end }}
```

The dot (`.`) always refers to the current context. Inside the loop, it's the current item, in this case one of the roles.

The dash (`-`) inside each action strips the spaces and line breaks on that side.

### If-else example

Check if the server has more than 5 boosts and respond based on it:

```go
{{ if gt .Server.BoostCount 5 -}}
   Your server has a lot of boosts!
{{- else -}}
   Your server doesn't have a lot of boosts yet :(
{{- end }}
```

### Dates and times

`currentTime` is the time the message is sent, in UTC. In a scheduled message, that is the time of each run. `discordTimestamp` turns a time into a Discord timestamp, which every viewer sees in their own timezone:

```go
Sent {{ discordTimestamp currentTime "R" }}, the event starts {{ discordTimestamp (newDate 2026 10 2 18 0 0) "F" }}
```

The second argument is the style: `t` (16:20), `T` (16:20:30), `d` (20/04/2021), `D` (20 April 2021), `f` (20 April 2021 16:20), `F` (Tuesday, 20 April 2021 16:20) or `R` (2 months ago). Leave it out for `f`. `newDate` takes year, month, day, hour, minute and second in UTC. `discordTimestamp` also accepts a Unix timestamp in seconds.

Because Discord shows timestamps in the viewer's timezone, a date can land on a different day for some people. Midnight UTC on October 2 shows as October 1 for anyone in the Americas. To show the UTC date to everyone, format it as text instead:

```go
{{ currentTime.Format "January 2, 2006" }}
```
