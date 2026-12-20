# Embed Generator facts sheet

```
Product: Embed Generator
One-line description: A visual editor for Discord messages. Build embeds, buttons, and select menus in the browser, then send them through a webhook or the Embed Generator bot.
Who it's for: Discord server owners, admins, and moderators who post announcements, rules, role menus, and other messages that need to look a certain way.
Reader's technical level: Server admins, mostly non-technical. They know Discord's own words, like server, channel, role, embed, slash command, and permission. Webhook is fine because the editor asks for a webhook URL, but say where to get one. Explain or avoid JSON, bot token, interaction, intent, and API.
Situations that bring people here, most common first. Ranked from search queries, landing pages, and editor events on 2026-11-02:
- Posting rules, an announcement, or another message as an embed instead of plain text.
- Colored text in a Discord message, through the Colored Text Generator.
- Fixing or updating a message that's already posted.
- Trying Discord's newer Components V2 layouts.
- A role menu where members pick their own roles with buttons or a select menu.
- Sending as a webhook with any name and avatar, without adding a bot.
- Moving over from Discohook, or opening a message someone shared as JSON or a link.
- A message that goes out on a schedule, once or on a recurring schedule.
- A custom slash command, like /rules, that replies with a prepared message. This one is rare.
Main alternatives:
- Discohook, also free and open source. It has welcome and goodbye messages, reaction roles, and flows with conditions. Checked 2026-10-30 for the Discohook comparison post.
- Discord's own message box, which can't build embeds or buttons.
- Discord's built-in scheduled messages. A beta for a small, random group of users since 2026-11-09. Works in DMs and channels and sends one plain message from your account. Discord hasn't published limits or a recurring option. Checked 2026-12-07 in Discord's patch notes and its 2026-11-19 update, and 2026-11-29 in the Beta Programs FAQ, for the scheduled messages post. Tried on 2026-12-07 on one of our accounts that Discord picked for the test: desktop app only, the mobile app's + menu has no option. Scheduled ones are in the Inbox (top right) under a Scheduled tab, each with buttons to send now, edit, reschedule, and cancel.
- Writing embed JSON by hand or with a general bot.
Why pick this one: Buttons and select menus that hand out roles, recurring scheduled messages, custom slash commands, and an AI assistant, all set up on one website, with nothing configured through commands in Discord. Free and open source under the MIT license.

Features (feature | what it means for the user | free or paid):
- Visual editor with a live preview | see the message the way Discord shows it before sending | free
- Send through a webhook without logging in | post with any name and avatar, no bot needed | free
- Send to a channel through the bot (Channel mode) | pick a server and channel instead of pasting a webhook URL | free
- Components V2 layouts: containers, sections, separators, media galleries, thumbnails in three sizes, collapsibles that members open and close | messages that look more like a page than an embed | free
- Overflow menus in Components V2: a "..." button with up to 8 items that run actions or open links | moderation or extra options without a row of buttons | free
- Buttons and select menus with actions: add, remove, or toggle roles, reply, send a DM, edit the message, check a permission | role menus and self-service replies without another bot | free, more actions per component on paid plans
- Role actions for other members: give, take, or toggle a role for the member in a custom command's User argument, a form's User Select field, or the members picked in a User Select, up to 10 at a time | a /give-role command for moderators | free
- Check Conditions action: replaces Check Permissions, which keeps working for actions that have it. Up to 10 conditions per action, all have to pass. Has Permissions, Has All Roles, and Has None of the Roles check whoever used it or a picked member. Isn't Whoever Uses It needs a picked member. Ranks Below Whoever Uses It and Text Matches need Premium | "only members without the Verified role", "can't /warn yourself or someone above you" | free, two conditions paid
- User, role, and channel selects: select menus where members pick users, roles, or channels from the server, and the actions can mention what they picked | "pick a member to shout out" without writing an option per member | free
- Send a message to another channel from a button, select menu, or command | reports go to a staff channel | paid
- Build the reply message inside the action instead of picking a saved message | one less saved message per reply | paid
- Saved messages | reuse a message instead of rebuilding it | free, more on paid plans
- Earlier versions of a saved message, kept when it's overwritten | go back to an older version | paid
- Forms | pop-ups that ask members for text, to pick users, roles, channels, a color, or from options (select menus, radio buttons, checkboxes), to upload files (up to 10 per field, optionally limited to images, videos, audio, or extensions), or show text such as instructions, opened from a button, select menu, or custom command, with the answers used in the reply | free, more forms on paid plans
- Send form answers to another tool (Zapier, n8n, Make, your own server) with the Send Answers to URL action | applications and reports end up in a spreadsheet or workflow without another bot | paid. One URL per form, signed with a per-form signing secret
- Variables like the member's name or the server's member count, written in single braces like {user.mention}, with conditions and functions inside the braces | the message fills in details when it goes out | free
- Scheduled messages: once, on a regular interval, or on a list of dates, with a calendar view | post on time without being online | one-time free, 1 recurring free, more on paid plans
- Sticky messages: a saved message that stays at the bottom of a channel. When something else is sent there, the old copy is deleted and posted again, at most once per chosen wait of 5 seconds to 15 minutes. One per channel, no forum or media channels (their posts work), no messages with a poll. It stops with a reason when it can no longer be posted, and saving it starts it again | rules or instructions stay in view | 1 free, more on paid plans
- AI assistant | describe the message and it builds it in the editor, or link pages like docs to build a FAQ from. It reads up to 3 linked pages per request, and pages behind a login can't be read | 5 prompts a month free, more on paid plans
- Bot profile in Server Settings: Embed Generator's name, avatar, banner, and bio in one server, set in the Bot Profile tab. Members see it on the bot's replies, in the member list, and on its profile. Discord still shows Embed Generator above its commands in the / menu, and webhook messages keep their own name and avatar. Needs the Change Nickname permission, which @everyone has by default. Saved at most twice a minute. Stays for 7 days after the plan ends, then goes back to the default | your server's name on the bot without creating a bot | paid
- Custom bot | replies to buttons and custom commands use your bot's name and avatar. Set up in the Bot Profile tab. Paused 7 days after the plan ends, and it starts again with the same settings on renewal | paid
- Custom commands | slash commands for your members that reply with your messages, each limited to members with the permissions you pick under Who can use it, or open to everyone | paid
- Server access settings: pick who can use Embed Generator for a server by one permission (Manage Webhooks, Manage Messages, Manage Server, or Administrator only) and for up to 5 roles and members. Owner and administrators always have access and are the only ones who can change it. Default is Manage Webhooks | give the dashboard to a staff role without handing out Manage Webhooks, or lock it down to admins | free
- Audit Log in Server Settings: messages sent and edited through Embed Generator, changes to saved messages, scheduled messages, forms, commands, the bot profile, the custom bot, and access, plus webhooks created or deleted in Discord. Only the owner and administrators see it. Never stores message content | see who sent or changed what | free for 7 days, 30 days on Premium and Ultimate
- Webhooks in Server Settings: every webhook in the server's channels and who created it, grouped by the bot that made it, deleted ones kept a year. Only the owner and administrators see it. No webhook URLs | find out where a webhook came from and which bots post in the server | free
- Who Sent This in a message's Apps menu in Discord: names who sent and last edited a message through Embed Generator, as far back as the Audit Log goes, or for other webhooks the webhook and who created it. Members with Manage Messages or Manage Webhooks can use it, and only they see the answer | find out who's behind a webhook message | free
- Restore and edit sent messages | fix a typo in a message that's already posted | free
- Polls | a question with up to 10 answers that members vote on, shown below the embeds | free
- Import Discohook JSON, backups, and ?data= links | bring existing messages over without rebuilding them | free
- Fluxer webhooks | send the same messages to Fluxer | free
- Colored Text Generator | text in red, green, blue, and other colors that Discord shows inside a code block | free
- Embed Links with a custom component | a link that unfurls in Discord into a layout with markdown, images, and link buttons | free, but the preview ends with a "Link preview from message.style" line unless the logged-in user bought a paid plan or the one-time removal
- Phishing protection for Embed Links | links can't lead to sites on the phish.sinking.yachts list or through link shorteners like tinyurl.com and bit.ly, and a link whose site is added to the list later shows "Link blocked" in Discord and leads to message.style/blocked-link | free
- Timestamp Generator | pick a date, time, and timezone and copy a timestamp that shows in each reader's own timezone, including relative times like "in 3 hours" | free
- Snowflake Decoder | paste any Discord ID to see when it was created, or turn a date into an ID | free
- /embed, /message, /format, and /image in Discord | build or copy messages without opening the website | free

Plan limits are read from the prod config on 2026-11-02. That file is the source of truth. https://message.style/api/premium/plans serves the free plan, with an empty name, and the paid plans from it. embedg.example.toml is the dev config and doesn't match production. The audit log days are audit_log_days in the config. Plans without it get 7 days, or 30 with is_premium, which is what prod has.

Free plan:
- 25 saved messages, with no earlier versions kept.
- 3 actions per button or select menu.
- 5 scheduled messages, 1 of them recurring.
- 1 sticky message.
- 3 forms.
- 5 AI assistant prompts a month.
- Images up to 1 MB.
- Audit log of the last 7 days.
- No bot profile, no custom bot, no custom commands, no sending to other channels, no replies built in the action.
- Embed Links with a custom component end with a "Link preview from message.style" line. It's left out only for links created while logged in by someone who bought Premium, Ultimate, or the one-time removal, since a plan bought by someone else for a server doesn't count. Links created before the purchase keep the line.

Paid plans:
- Premium: $4.99 a month per server. 100 saved messages, 5 versions each. 10 actions per component. 25 scheduled messages, all of them can be recurring. 10 sticky messages. 10 forms. 100 AI prompts a month. Bot profile. Custom bot. 25 custom commands. Images up to 8 MB. Audit log of the last 30 days.
- Ultimate: $9.99 a month per server. Everything in Premium. 500 saved messages, 50 versions each. 15 actions per component. 100 scheduled messages, all of them can be recurring. 25 sticky messages. 25 forms. 250 AI prompts a month. 50 custom commands. Images up to 8 MB. Audit log of the last 30 days.
- Yearly, website only: Premium $49.99 a year and Ultimate $99.99 a year, close to 10 times the monthly price. That saves $9.89 and $19.89 against 12 monthly payments, which copy rounds to "2 months free". Discord's store has no yearly subscriptions. Pick Yearly with the switch above the plans on the Premium page and /pricing. The switch starts on Monthly, or on Yearly for a server that pays yearly already or a link with ?billing=yearly from /pricing.
- Premium Lifetime $99.99 and Ultimate Lifetime $199.99, paid once. Discord's store shows them in the buyer's local currency, like €99.99 in Europe, but the prices are set in dollars. On the website the server is picked at checkout, and a server with an active website subscription has to cancel it first. Bought in Discord's store, it's activated on a server from /premium in the app. It stays on that server. Moving it to another server is done by hand on request to contact@message.style.
- One-time removal of the embed link line: $2.99, paid once. Live in the store, price checked in the Developer Portal on 2026-11-30. It belongs to your Discord account, not a server, and only removes the "Link preview from message.style" line from Embed Links you create. message.style/premium/embed-links opens its store page in Discord. Its name in the store: Remove Link Attribution. On the website it's bought from the Embed Links page, with Buy in Discord as the other option.
- Don't mention plans that aren't for sale.
- A plan belongs to one server, not to your account. The one-time removal of the embed link line is the exception.
- Prices are set in Discord's store and in Paddle, not in the config, read from the Developer Portal on 2026-11-30. Both are in dollars and the monthly and lifetime prices must stay the same, because Discord's developer policy doesn't allow a lower price elsewhere. Yearly billing exists only on the website, with no Discord equivalent to compare against. The store lists the plans as Premium Server, Ultimate Server, Premium Server Lifetime, and Ultimate Server Lifetime.
- Two ways to buy. The main one is the Premium page in the app (message.style/app/premium), where Paddle takes the payment with a card or PayPal. Paddle is the Merchant of Record for these orders, which the terms and refund policy say. The second is Discord's store, through Discord's app subscriptions. message.style/premium/discord opens the Embed Generator store page in Discord. Copy has to work for both.
- On the website, Paddle shows each visitor the price in their currency with their country's tax, like €4.58 a month for Premium in Germany, VAT included. Paddle converts the dollar price at its own rate, so the amount in other currencies changes over time. Quote the dollar price in copy, and don't promise a price in another currency.
Trial, refunds, cancellation:
- No trial. The free plan has no time limit and needs no payment details.
- Bought on the website: refund on request within 14 days of the first payment of a subscription, of a lifetime purchase, or of any yearly payment, and within 3 days of a monthly renewal. No reason needed. Paddle asked for 14 days in its payout review on 2026-12-13, because its Buyer Terms promise a 14-day refund. Its Refund Policy only requires that for first payments and UK yearly renewals. Don't go below that. Refunds and all other payment questions go to contact@message.style. Don't point people to paddle.net. The rules are on message.style/refund.
- Bought in Discord's store: Discord handles refunds under its own rules, because it takes the payment. Point people to Discord support.
- Cancel any time. A website subscription is canceled, kept after a cancel, switched between Premium and Ultimate or between monthly and yearly, or given a new card on the Premium page in the app, only by the person who bought it. Switching takes effect right away. Moving up charges the difference for the rest of the month or year, and moving down leaves credit for later payments. Switching between monthly and yearly starts a new period that day and takes the unused part off. A Discord subscription is managed in Discord, and "Manage Subscription" on /premium in the app leads there.

Stats (number | what it counts | source | date checked):
- 289,000 | servers the bot is in | guild_count in Discord's app directory | 2026-11-02
- 280,000+ | servers, shown on the landing page and in the Discord directory description | rounded down by hand from the count above | 2026-11-02
- 3,000,000+ | messages sent
- 717 | GitHub stars on merlinfuchs/embed-generator | GitHub API | 2026-11-02
- 2018 | year the Embed Generator bot was created | creation date in the bot's Discord application ID | 2026-11-02

Main page action: "Open App", which goes to the editor. The bot invite ("Invite the bot") is secondary. message.style/pricing and the Premium page in the app lead with the plan cards. message.style/premium leads to /pricing.

Exact names of commands, settings, and pages users see:
- /embed
- /message restore, /message dump
- /format text, user, channel, role, emoji
- /image avatar, icon, emoji
- /help, /invite, /website
- Message context menu: Restore Message, Dump Message, Who Sent This. User context menu: Avatar Url, Format Mention.
- Send modes: Webhook and Channel.
- App pages: Message Editor, Saved Messages, Scheduled Messages, Sticky Messages, Forms, Commands, Utility Tools (Colored Text Generator, Timestamp Generator, Embed Links, Snowflake Decoder, Webhook Info), Premium, Server Settings (tabs Access, Audit Log, Webhooks, Bot Profile, with the custom bot below the profile), App Settings (in the account menu, saved in the browser). The editor is at message.style/app/editor.
- Plans: Free, Premium, and Ultimate.
- Buttons on the Premium page: Get Premium, Get Ultimate, Upgrade to Ultimate, Log in to get Premium, Activate Premium, Pay once instead, Change payment method, Cancel subscription, Keep my subscription, Switch to Premium, Switch to yearly billing, Switch to monthly billing, Manage Subscription. Above the cards: the Monthly and Yearly switch, with a "2 months free" badge worked out from the prices. Below the cards: Compare all features, which opens /pricing, and Subscribe in Discord instead. Upsells elsewhere in the app say Buy in Discord.
- Pricing page: message.style/pricing, with Free, Premium, and Ultimate cards, a table of every limit, and an FAQ.
- Links: message.style/pricing, /premium (leads to /pricing), /premium/discord (Discord's store), /invite, /discord (support server), /source (GitHub), /newsletter (email signup), status.message.style.
- Discord permissions by Discord's names, like Manage Webhooks, which /embed needs.

Words users use:
Words to never use:
- "guild" for a Discord server.
- "EmbedG" or "embedg". Those are code names. The product is Embed Generator. message.style is the domain, not the product name.
- "periodic" or "repeating" for scheduled messages. Say recurring.
- "consumable" or "entitlement". Say lifetime and plan.
- "advanced actions" or "advanced action types". Name what the user can do, like sending to another channel.
- "KV", "key-value", or "template ops".
- "Pro", or any plan name not listed above.

Project-specific rules:
- Say "Embed Generator Premium" on the first mention on a page or in a bot reply, and in anything read out of context: meta descriptions, FAQ answers, blog posts, and the Discord directory text. Say "Premium" after that, and in buttons, table headers, and badges. Ultimate is always "Ultimate".
- A recurring scheduled message is one sent more than once, on a regular interval or on a list of dates. Both count toward the 1 free one. "Repeat" only appears as the name of the tab in the schedule editor.
- Say "buttons and select menus" when it's about what the user builds or clicks. Say "interactive components" when a general term reads better, like in a heading over both. Never "button roles" alone, since the actions do more than roles. "Role menu" is fine for the role use case.
- The bot's per-server profile is "bot profile" in prose and "Bot Profile" as the tab name. Don't call it a nickname, since it also covers the avatar, banner, and bio.
- The feature is "custom bot" in the app, docs, and prose. Marketing pages about it also say "white label" once, in the title, a heading, or the meta description, so people searching for it find the page: "Use a custom bot (white label) for replies and commands." Write "white label" as a noun and "white-label" before a noun, like "white-label bot". Never "whitelabel".
- Limits shown in the app and on /pricing come from /api/premium/plans when the page loads. Everywhere else they're typed by hand and go stale when the config changes. Prefer wording without a number where the number isn't the point. When a limit changes, update these places:
  - embedg-site/src/components/HomePremium.tsx
  - embedg-site/docs/features/interactive-components.md, embedg-site/docs/guides/interactive-components.md, and the FAQ in embedg-site/src/pages/features/interactive-components/index.tsx
  - embedg-site/docs/guides/custom-commands.md
  - embedg-site/docs/guides/scheduled-messages.md and embedg-site/src/pages/features/scheduled-messages/index.tsx
  - embedg-site/docs/guides/sticky-messages.md and the FAQ, hero, and closing line in embedg-site/src/pages/features/sticky-messages/index.tsx
  - embedg-site/docs/guides/forms.md and the FAQ, hero, and closing line in embedg-site/src/pages/features/forms/index.tsx
  - the Discohook comparison post in embedg-site/blog
  - the Discord directory description and the store tier benefits in the Developer Portal
- The Premium price is typed by hand in embedg-site/src/components/HomePremium.tsx, embedg-site/src/pages/pricing.tsx, embedg-site/docs/premium.md, the Discohook comparison post, and the Discord directory description. The Ultimate price is in pricing.tsx, docs/premium.md, and the directory description. The lifetime prices are in pricing.tsx and docs/premium.md. Change all of them together with the store.
- Variables are written in single braces, like {user.mention}, {server.member_count}, or {server.member_count > 1000 ? "big" : "small"}. A placeholder is a { directly followed by a letter or _, up to the matching } on the same line. Anything else with braces, like { x }, {}, or {{, is plain text. \{ sends a literal {, also inside code blocks. A placeholder that can't be filled in is sent exactly as written, and the editor warns about it. Loops and if-else blocks over several lines aren't supported yet.
- Where variables work: messages the bot sends to a channel, also scheduled and sticky messages, have server and channel. Messages sent through a webhook fill in none. Replies to buttons and select menus add user (also member), and selected and selected_ids for User, Role, User & Role, and Channel Selects. Custom command replies add command and args.my_option. Form replies add form.my_field and form_ids.my_field.
- {user} prints the mention, {server} the name, {channel} the mention. Times print as Discord timestamps, which readers see in their own timezone. user.name is the username, user.display_name the display name or else the username, user.nick the server nickname or empty.
- Discohook's names work too: member is the same as user, member.tag, server.members, server.boosts, and created, created_relative, and created_long on user and server.
- Functions are camelCase, variables snake_case. formatTime takes patterns like YYYY-MM-DD, with words in [brackets]. randInt(1, 6) includes both ends. discordTimestamp makes a Discord timestamp.
- The old double-brace variables, like {{ .Interaction.User.Mention }}, keep working in messages, commands, and forms made before single braces. New ones use single braces. The docs call the old syntax "legacy variables" and only describe it on its own page, docs/guides/legacy-variables.md. Don't show it in examples elsewhere.
- The bot doesn't see members join or leave. Never promise welcome messages, member events, or anything that needs a member list.
- Never claim Embed Generator does everything another product does, or is the only tool that does something.
- Legal pages (terms, privacy, cookies, imprint) are written separately. Don't edit them in a copy pass.

Language notes:
- English only. The site and app have no other locales.
```
