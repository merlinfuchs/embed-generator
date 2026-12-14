package variables

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
)

const (
	guildID   = "1100000000000000000"
	channelID = "1200000000000000000"
	userID    = "1300000000000000000"
	argUserID = "1310000000000000000"
	roleID    = "1400000000000000000"
)

// A slash command used in a server, with arguments of every kind that has an env.
var commandInteraction = fmt.Sprintf(`{
	"id": "1500000000000000000",
	"application_id": "1600000000000000000",
	"type": 2,
	"token": "token",
	"version": 1,
	"guild_id": %[1]q,
	"channel": {"id": %[2]q, "type": 0, "guild_id": %[1]q, "name": "general", "topic": "Say hi"},
	"member": {
		"user": {"id": %[3]q, "username": "kite", "global_name": "Kite", "discriminator": "0"},
		"nick": "Kitty",
		"roles": [%[5]q],
		"joined_at": "2024-01-02T03:04:05Z"
	},
	"data": {
		"id": "1700000000000000000",
		"name": "greet",
		"type": 1,
		"options": [
			{"name": "text", "type": 3, "value": "hello"},
			{"name": "amount", "type": 4, "value": 3},
			{"name": "loud", "type": 5, "value": true},
			{"name": "who", "type": 6, "value": %[4]q},
			{"name": "role", "type": 8, "value": %[5]q},
			{"name": "where", "type": 7, "value": %[2]q}
		],
		"resolved": {
			"users": {%[4]q: {"id": %[4]q, "username": "old", "discriminator": "1234", "bot": true}},
			"members": {%[4]q: {"nick": "Oldie", "roles": []}},
			"roles": {%[5]q: {"id": %[5]q, "name": "Mods", "color": 5793266, "position": 1}},
			"channels": {%[2]q: {"id": %[2]q, "name": "general", "type": 0}}
		}
	}
}`, guildID, channelID, userID, argUserID, roleID)

func commandContext(t *testing.T) *Context {
	t.Helper()

	interaction, err := discord.UnmarshalInteraction([]byte(commandInteraction))
	if err != nil {
		t.Fatal(err)
	}
	src := NewSource(context.Background(), nil)
	return NewContext(NewInteractionProvider(src, interaction))
}

func TestParseAndExecute(t *testing.T) {
	c := commandContext(t)

	for text, want := range map[string]string{
		"{user.mention}":              "<@" + userID + ">",
		"Hi {user}!":                  "Hi <@" + userID + ">!",
		"{user.id}":                   userID,
		"{user.name} {user.username}": "kite kite",
		"{user.display_name}":         "Kite",
		"{user.nick}":                 "Kitty",
		"{user.tag}":                  "kite",
		"{user.discriminator}":        "0",
		"{user.bot}":                  "false",
		"{user.joined_at}":            "1704164645",
		"{user.role_ids}":             roleID,
		"{join(map(user.roles, .mention), \" \")}": "<@&" + roleID + ">",
		"{len(user.roles)}":                        "1",
		"{member.mention}":                         "<@" + userID + ">",
		"{member.display_name}":                    "Kite",
		"{server.id}":                              guildID,
		"{channel}":                                "<#" + channelID + ">",
		"{channel.name}":                           "general",
		"{channel.topic}":                          "Say hi",
		"{command}":                                "</greet:1700000000000000000>",
		"{command.name}":                           "greet",
		"{args.text}":                              "hello",
		"{args.amount * 2}":                        "6",
		"{args.amount > 1 ? \"items\" : \"item\"}":   "items",
		"{args.loud ? upper(args.text) : args.text}": "HELLO",
		"{args.who}":                      "<@" + argUserID + ">",
		"{args.who.nick}":                 "Oldie",
		"{args.who.tag}":                  "old#1234",
		"{args.who.bot}":                  "true",
		"{args.role}":                     "<@&" + roleID + ">",
		"{args.role.name}":                "Mods",
		"{args.role.color}":               "#5865f2",
		"{args.where}":                    "<#" + channelID + ">",
		"{args.where.name}":               "general",
		`{user.name + "}"}`:               "kite}",
		`\{user}`:                         "{user}",
		"{discordTimestamp(0, \"R\")}":    "<t:0:R>",
		"{discordTimestamp(\"42\")}":      "<t:42>",
		"{formatTime(0)}":                 "1970-01-01 00:00",
		"{formatTime(0, \"YYYY-MM-DD\")}": "1970-01-01",
		"{formatTime(0, \"HH:mm\", \"Europe/Berlin\")}":                "01:00",
		"{formatTime(1735689600, \"dddd, MMMM D, YYYY [at] h:mm A\")}": "Wednesday, January 1, 2025 at 12:00 AM",
		"{formatTime(1735740000, \"ddd D MMM YY, hh:mm:ss a\")}":       "Wed 1 Jan 25, 02:00:00 pm",
		"{randInt(1, 1)}":         "1",
		"{randInt(1)}":            "1",
		"{args.amount + 0.5}":     "3.5",
		"{map([1, 2, 3], # * 2)}": "2, 4, 6",
		"{{\"a\": 1}}":            "{{\"a\": 1}}",
	} {
		got, err := c.ParseAndExecute(text)
		if err != nil {
			t.Errorf("%s: %v", text, err)
			continue
		}
		if got != want {
			t.Errorf("%s = %q, want %q", text, got, want)
		}
	}
}

func TestCreatedFields(t *testing.T) {
	c := commandContext(t)

	for text, style := range map[string]string{
		"{user.created}":            "d",
		"{user.created_relative}":   "R",
		"{user.created_long}":       "F",
		"{server.created}":          "d",
		"{member.created_relative}": "R",
	} {
		got, err := c.ParseAndExecute(text)
		if err != nil {
			t.Fatal(err)
		}
		if !regexp.MustCompile(`^<t:\d+:` + style + `>$`).MatchString(got) {
			t.Errorf("%s = %q, want a timestamp in style %s", text, got, style)
		}
	}

	got, err := c.ParseAndExecute("{now()}")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^<t:\d+>$`).MatchString(got) {
		t.Errorf("{now()} = %q, want a timestamp", got)
	}
}

// Placeholders that don't resolve are sent exactly as written.
func TestUnresolvedStaysLiteral(t *testing.T) {
	c := commandContext(t)

	for _, text := range []string{
		"{reason}",
		"{user.mentoin}",
		"{args.missing}",
		"{args.missing.name}",
		"{form.reason}",
		"{selected}",
		"{upper(}",
		"{nope()}",
		"{randInt(2, 1)}",
		"{discordTimestamp(0, \"x\")}",
		"{formatTime(0, \"YYYY\", \"Mars/Olympus\")}",
		"{randInt(0, 9223372036854775807)}",
		"{x.y.z}",
		// The server can't be fetched without guild state.
		"{server.name}",
		"{server.member_count}",
		"Hello {prefix}help and {user}",
		"{" + strings.Repeat("a", MaxExpressionLength+1) + "}",
	} {
		want := text
		if text == "Hello {prefix}help and {user}" {
			want = "Hello {prefix}help and <@" + userID + ">"
		}

		got, err := c.ParseAndExecute(text)
		if err != nil {
			t.Errorf("%s: %v", text, err)
			continue
		}
		if got != want {
			t.Errorf("%s = %q, want it unchanged", text, got)
		}
	}
}

// Without a server, channel or command, their placeholders stay as written.
func TestUnavailableVariables(t *testing.T) {
	c := NewContext()

	for _, text := range []string{"{user}", "{server.name}", "{channel.mention}", "{args.text}", "{command}"} {
		got, err := c.ParseAndExecute(text)
		if err != nil {
			t.Fatal(err)
		}
		if got != text {
			t.Errorf("%s = %q, want it unchanged", text, got)
		}
	}
}

func TestGuildAndChannelProviders(t *testing.T) {
	src := NewSource(context.Background(), nil)
	channel := discord.GuildTextChannel{}
	if err := channel.UnmarshalJSON([]byte(`{"id": "` + channelID + `", "type": 0, "name": "news", "topic": "Updates"}`)); err != nil {
		t.Fatal(err)
	}

	c := NewContext(
		NewGuildProvider(src, mustID(guildID), &discord.Guild{Name: "Kite HQ", PremiumSubscriptionCount: 4, PremiumTier: 1}),
		NewChannelProvider(src, mustID(channelID), channel),
	)

	for text, want := range map[string]string{
		"{server}":              "Kite HQ",
		"{server.name}":         "Kite HQ",
		"{server.boosts}":       "4",
		"{server.boost_count}":  "4",
		"{server.boost_level}":  "1",
		"{server.description}":  "",
		"{server.member_count}": "{server.member_count}",
		"{channel.name}":        "news",
		"{channel.topic}":       "Updates",
	} {
		got, err := c.ParseAndExecute(text)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s = %q, want %q", text, got, want)
		}
	}
}

// A server that can't be fetched is shown as its ID, like the legacy engine does.
func TestServerFallsBackToID(t *testing.T) {
	c := NewContext(NewGuildProvider(NewSource(context.Background(), nil), mustID(guildID), nil))

	got, err := c.ParseAndExecute("{server}")
	if err != nil {
		t.Fatal(err)
	}
	if got != guildID {
		t.Errorf("{server} = %q, want %q", got, guildID)
	}
}

func TestFormAndSelectProviders(t *testing.T) {
	c := NewContext(
		NewFormProvider(map[string]string{"reason": "spam", "who": "<@1>"}, map[string]string{"who": "1"}),
		NewSelectProvider("<@1> <@2>", "1 2"),
	)

	for text, want := range map[string]string{
		"{form.reason}":                     "spam",
		"{form.who} {form_ids.who}":         "<@1> 1",
		"{selected}":                        "<@1> <@2>",
		"{len(split(selected_ids, \" \"))}": "2",
	} {
		got, err := c.ParseAndExecute(text)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s = %q, want %q", text, got, want)
		}
	}
}

func TestOutputIsBounded(t *testing.T) {
	c := NewContext()

	_, err := c.ParseAndExecute(`{repeat("x", 3000)}{repeat("x", 3000)}`)
	if !errors.Is(err, ErrOutputTooLong) {
		t.Fatalf("got %v, want ErrOutputTooLong", err)
	}

	// Literal text doesn't count, only what placeholders expand to.
	text := strings.Repeat("x", 5000) + `{repeat("y", 10)}`
	got, err := c.ParseAndExecute(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5010 {
		t.Errorf("got %d characters, want 5010", len(got))
	}
}

func TestTextIsBounded(t *testing.T) {
	_, err := NewContext().ParseAndExecute("{" + strings.Repeat("a", MaxTemplateLength) + "}")
	if !errors.Is(err, ErrTemplateTooLong) {
		t.Fatalf("got %v, want ErrTemplateTooLong", err)
	}
}

func TestEvalCompileError(t *testing.T) {
	_, err := Eval("upper(", Env{})
	var compileErr *CompileError
	if !errors.As(err, &compileErr) {
		t.Fatalf("got %v, want a CompileError", err)
	}

	_, err = Eval(`int(x)`, Env{"x": "a"})
	if errors.As(err, &compileErr) {
		t.Fatalf("got a CompileError for a value of the wrong type")
	}
}

func TestParseAndExecuteMessage(t *testing.T) {
	text := "{user.display_name}"
	msg := &actions.MessageWithActions{
		Content: text,
		Embeds:  []actions.Embed{{Embed: discord.Embed{Title: text, Fields: []discord.EmbedField{{Value: text}}}}},
		Components: []actions.ComponentWithActions{{
			Type:       discord.ComponentTypeContainer,
			Components: []actions.ComponentWithActions{{Type: discord.ComponentTypeTextDisplay, Content: text}},
		}},
	}

	if err := commandContext(t).ParseAndExecuteMessage(msg); err != nil {
		t.Fatal(err)
	}

	for name, got := range map[string]string{
		"content":      msg.Content,
		"embed title":  msg.Embeds[0].Title,
		"field value":  msg.Embeds[0].Fields[0].Value,
		"text display": msg.Components[0].Components[0].Content,
	} {
		if got != "Kite" {
			t.Errorf("%s = %q, want %q", name, got, "Kite")
		}
	}
}

func mustID(s string) common.ID {
	return snowflake.MustParse(s)
}
