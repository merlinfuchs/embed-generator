---
sidebar_position: 7
description: "Message variables in Embed Generator, like {user.mention} or {server.member_count}, filled in when the bot sends a message. Where each one works, conditions, lists, timestamps and functions."
---

# Message variables

Variables fill in details when a message goes out, like the member who clicked a button or the server's member count. Write a variable in single braces anywhere in the text of a message. For example, `{user.mention}` in the reply to a button mentions whoever clicked it.

```
Hey {user}! Your user ID is `{user.id}`.

{user.avatar_url}
```

![A reply with the member's mention, ID and avatar filled in](./variables-response.webp)

## Placeholders

A placeholder starts with `{` followed directly by a letter or `_`. It ends at the matching `}` on the same line. Any other braces are plain text, so `{ x }`, `{}`, `{"a": 1}`, and `{{` are sent as they are.

To write a `{` that would start a placeholder, put a backslash in front of it. `\{user}` is sent as `{user}`. This works everywhere in the message, also inside code blocks.

A placeholder that can't be filled in is sent exactly as you wrote it. That happens when the name is misspelled, when the variable isn't available where the message is sent, or when it has no value, like a command option the member left empty. Text like `{reason}` that you wrote for another bot is sent unchanged too. The editor warns you about placeholders that won't be filled in.

## Where variables work

| Where the message is sent                                          | Variables                                         |
| ------------------------------------------------------------------ | ------------------------------------------------- |
| Through a webhook                                                  | None, placeholders are sent as written            |
| By the bot to a channel, also as a scheduled or sticky message     | `server`, `channel`                               |
| Reply to a button or select menu                                   | `server`, `channel`, `user`                       |
| Reply to a User, Role, User & Role, or Channel Select              | `server`, `channel`, `user`, `selected`, `selected_ids` |
| Reply to a [custom command](./custom-commands)                     | `server`, `channel`, `user`, `command`, `args`    |
| Reply to a [form](./forms)                                         | `server`, `channel`, `user`, `form`, `form_ids`   |

`member` is the same as `user` everywhere `user` works.

## Variables

### Members

`{user}` mentions whoever used the button, select menu, command, or form.

| Variable                  | What it is                                                                     |
| ------------------------- | ------------------------------------------------------------------------------ |
| `user.mention`            | The mention, like `{user}`                                                     |
| `user.id`                 | The user ID                                                                    |
| `user.name`               | The username. `user.username` is the same                                      |
| `user.display_name`       | The display name of the account, or the username if there is none              |
| `user.nick`               | The nickname in this server, empty if there is none                            |
| `user.tag`                | The username, with #1234 for accounts that still have a discriminator          |
| `user.discriminator`      | `0` for accounts without one                                                   |
| `user.avatar_url`         | The avatar in this server, or the default avatar if there is none              |
| `user.default_avatar_url` | The default avatar                                                             |
| `user.banner_url`         | The banner, empty if there is none                                             |
| `user.bot`                | `true` for bots                                                                |
| `user.roles`              | The member's roles. Each role has the fields below                             |
| `user.role_ids`           | The IDs of the member's roles                                                  |
| `user.joined_at`          | When the member joined the server, as a Unix timestamp in seconds              |
| `user.created`            | When the account was created, as a date                                        |
| `user.created_long`       | When the account was created, as a date and time                               |
| `user.created_relative`   | When the account was created, like "3 years ago"                               |
| `user.created_at`         | When the account was created, as a Unix timestamp in seconds                   |

### Roles

Roles come from `user.roles` and from role options of a command. A role on its own prints its mention. Each role has these fields:

| Field     | What it is                                      |
| --------- | ----------------------------------------------- |
| `mention` | The mention                                     |
| `id`      | The role ID                                     |
| `name`    | The name                                        |
| `color`   | The color, like `#5865f2`, empty if it has none |

### Server

`{server}` is the server's name.

| Variable                  | What it is                                                  |
| ------------------------- | ----------------------------------------------------------- |
| `server.name`             | The name                                                    |
| `server.id`               | The server ID                                               |
| `server.description`      | The description                                             |
| `server.icon_url`         | The icon, empty if there is none                            |
| `server.banner_url`       | The banner, empty if there is none                          |
| `server.member_count`     | The number of members, which Discord gives as an estimate   |
| `server.boost_count`      | The number of boosts                                        |
| `server.boost_level`      | The boost level, 0 to 3                                     |
| `server.created`          | When the server was created, as a date                      |
| `server.created_long`     | When the server was created, as a date and time             |
| `server.created_relative` | When the server was created, like "3 years ago"             |
| `server.created_at`       | When the server was created, as a Unix timestamp in seconds |

### Channel

`{channel}` mentions the channel the message is sent to, or where the button, select menu, command, or form was used.

| Variable          | What it is                          |
| ----------------- | ----------------------------------- |
| `channel.mention` | The mention                         |
| `channel.id`      | The channel ID                      |
| `channel.name`    | The name                            |
| `channel.topic`   | The topic, empty if there is none   |

### Commands

`{command}` mentions the command that was used, so members can click it to run it again. `command.name` is its name, with the subcommand after it. `command.id` is its ID.

`{args.my_option}` is what the member entered for an option of the command. Replace `my_option` with the name of the option. Text, number, and true or false options give the value itself. The other types have fields:

- A user option has the same fields as `user`, like `{args.target.display_name}`. On its own it prints the mention.
- A role option has the fields of a role and prints the mention.
- A channel option has the fields of a channel and prints the mention.
- A file option has `url`, `filename`, `size` in bytes, and `id`. On its own it prints the URL.

### Forms

`{form.my_field}` is the answer to a field of the form, and `{form_ids.my_field}` the IDs or values of what was picked. Replace `my_field` with the variable name of the field. The [forms guide](./forms#using-what-members-entered) lists what each type of field gives you.

### Select menus

In the reply to a User, Role, User & Role, or Channel Select, `{selected}` mentions what the member picked and `{selected_ids}` lists the IDs. Both are separated by spaces. See [user, role, and channel selects](./interactive-components#user-role-and-channel-selects).

### Names from Discohook

Placeholders written for Discohook work too, so messages you [move from Discohook](./migrating-discohook) keep them. `member` is the same as `user`, and `{member.tag}`, `{user.created}`, `{user.created_relative}`, and `{user.created_long}` work as written. `{server.members}` is the same as `{server.member_count}`, and `{server.boosts}` the same as `{server.boost_count}`.

## How values are shown

- `{user}`, `{channel}`, `{command}`, and roles print their mention. `{server}` prints the server's name.
- Times print as Discord timestamps. Discord shows them to every reader in their own timezone.
- Lists print with a comma between the items. `{user.roles}` sends something like `@Moderator, @Gamer`.
- True and false print as `true` and `false`.

## Expressions

A placeholder can hold an expression instead of a single variable. Compare values, pick between two texts, or call one of the [functions](#functions).

Pick a text with `condition ? "if yes" : "if no"`:

```
Your server is {server.member_count > 1000 ? "big" : "small"}.
You bought {args.amount} {args.amount > 1 ? "items" : "item"}.
```

Compare with `==`, `!=`, `<`, `>`, `<=`, and `>=`. Combine conditions with `and`, `or`, and `not`. Join texts with `+`.

`user.nick` is empty for members without a nickname. To show the nickname or else the display name, check for the empty text:

```
{user.nick != "" ? user.nick : user.display_name}
```

`??` picks the second value when the first has none, like a command option the member left empty:

```
Reason: {args.reason ?? "No reason given"}
```

This mentions the member picked in a `target` option, or whoever used the command if no one was picked:

```
{args.target ?? user}
```

Lists work with `map`, `join`, and `len`. This mentions every role of the member, separated by commas, and counts them:

```
Your roles: {join(map(user.roles, .mention), ", ")}
That's {len(user.roles)} roles.
```

`discord_timestamp` turns a time or Unix timestamp into a Discord timestamp. The second value is the style:

```
Sent {discord_timestamp(now(), "R")}
You joined {discord_timestamp(user.joined_at, "D")}
The event starts {discord_timestamp(date("2026-12-24T18:00:00Z"), "F")}
```

| Style | Shows as                       |
| ----- | ------------------------------ |
| `t`   | 16:20                          |
| `T`   | 16:20:30                       |
| `d`   | 20/04/2021                     |
| `D`   | 20 April 2021                  |
| `f`   | 20 April 2021 16:20            |
| `F`   | Tuesday, 20 April 2021 16:20   |
| `R`   | 2 months ago                   |

Leave the style out for `f`. In a scheduled message, `now()` is the time of each send.

Because Discord shows timestamps in each reader's timezone, a date can land on a different day for some people. Midnight UTC on October 2 shows as October 1 for anyone in the Americas. To show the same date to everyone, turn it into text with `format_time`. The layout is written as Go writes the date January 2, 2006 at 15:04:05, and the last value is the timezone:

```
{format_time(now(), "January 2, 2006", "Europe/Berlin")}
```

Without a timezone, `format_time` uses UTC.

Some more:

```
{upper(user.name)}
You rolled a {rand_int(1, 7)}
```

## Functions

| Function                                            | What it does                                                                     |
| --------------------------------------------------- | -------------------------------------------------------------------------------- |
| `now()`                                             | The current time                                                                 |
| `date("2026-12-24")`                                | A time from a text                                                               |
| `discord_timestamp(time, "R")`                      | A time or Unix timestamp as a Discord timestamp, in one of the styles above      |
| `format_time(time, "2006-01-02", "Europe/Berlin")`  | A time as text in a layout, with an optional timezone                            |
| `rand_int(1, 7)`                                    | A random whole number from the first up to but not including the second, here 1 to 6 |
| `upper(text)`                                       | The text in upper case                                                           |
| `lower(text)`                                       | The text in lower case                                                           |
| `len(list)`                                         | The number of items, or of characters in a text                                  |
| `join(list, ", ")`                                  | The items as one text, with the separator between them                           |
| `map(list, .name)`                                  | Each item replaced by what follows, here its name                                |
| `filter(list, .name != "")`                         | The items that match the condition                                               |

Expressions are written in [Expr](https://expr-lang.org/docs/language-definition), and its other functions work too.

## Loops and blocks

Loops and if-else blocks that span several lines aren't supported yet. A placeholder has to fit on one line. Messages that use them with the old syntax keep working.

## Old syntax

Messages, custom commands, and forms made before single-brace variables use double braces, like `{{ .Interaction.User.Mention }}`. They keep working as they are. See [legacy variables](./legacy-variables) for that syntax.
