package actions

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
)

type MessageWithActions struct {
	Content         string                   `json:"content,omitempty"`
	Username        string                   `json:"username,omitempty"`
	AvatarURL       string                   `json:"avatar_url,omitempty"`
	TTS             bool                     `json:"tts,omitempty"`
	Embeds          []Embed                  `json:"embeds,omitempty"`
	AllowedMentions *discord.AllowedMentions `json:"allowed_mentions,omitempty"`
	Components      []ComponentWithActions   `json:"components,omitempty"`
	Poll            *Poll                    `json:"poll,omitempty"`
	Actions         map[string]ActionSet     `json:"actions,omitempty"`
	Flags           discord.MessageFlags     `json:"flags,omitempty"`
	// Variables picks the engine that fills in the variables of the message's texts.
	Variables Variables `json:"variables,omitempty"`
}

// Variables names the engine that fills in variables. Messages, commands and forms saved before
// there was a choice don't have the field and keep the legacy Go templates.
type Variables string

const (
	// VariablesLegacy is Go templates, like {{ .Interaction.User.Mention }}.
	VariablesLegacy Variables = ""
	// VariablesExpr is expressions in single braces, like {user.mention}.
	VariablesExpr Variables = "expr"
)

func (v *Variables) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	switch Variables(s) {
	case VariablesLegacy, VariablesExpr:
		*v = Variables(s)
		return nil
	}
	return fmt.Errorf("unknown variables %q, use \"expr\" or leave it out", s)
}

// Embed is an embed as the editor saves it. MessageWithActions.UnmarshalJSON decodes it, as the
// UnmarshalJSON promoted from discord.Embed would drop TimestampNow.
type Embed struct {
	discord.Embed
	// TimestampNow shows the time the message is sent instead of Timestamp.
	TimestampNow bool `json:"timestamp_now,omitempty"`
}

// EmbedsFromDiscord wraps embeds read from Discord, which only have fixed timestamps.
func EmbedsFromDiscord(embeds []discord.Embed) []Embed {
	if embeds == nil {
		return nil
	}
	res := make([]Embed, len(embeds))
	for i, e := range embeds {
		res[i] = Embed{Embed: e}
	}
	return res
}

// UnmarshalJSON reads embed timestamps itself. Imported and older saved messages carry
// "timestamp": "" for an embed without one, which time.Time rejects; anything else that
// isn't a date is still an error.
//
// It also drops the suppress embeds flag from a message with embeds, as Discord would hide them
// too. Imported and older saved messages can carry it without the user knowing.
func (m *MessageWithActions) UnmarshalJSON(data []byte) error {
	type message MessageWithActions
	// Without its UnmarshalJSON, which would otherwise be promoted and decode the whole embed.
	type embed discord.Embed
	var raw struct {
		message
		Embeds []struct {
			embed
			Timestamp    string `json:"timestamp"`
			TimestampNow bool   `json:"timestamp_now"`
			// Only Discord's own "components" embeds carry these. They can't be sent, so they're ignored.
			Components json.RawMessage `json:"components"`
		} `json:"embeds"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return decodeError(err)
	}

	*m = MessageWithActions(raw.message)
	m.Embeds = nil
	if raw.Embeds != nil {
		m.Embeds = make([]Embed, 0, len(raw.Embeds))
	}
	for i, e := range raw.Embeds {
		embed := discord.Embed(e.embed)
		if e.Timestamp != "" {
			t, err := time.Parse(time.RFC3339, e.Timestamp)
			if err != nil {
				return fmt.Errorf("embed %d has an invalid timestamp %q", i+1, e.Timestamp)
			}
			embed.Timestamp = &t
		}
		m.Embeds = append(m.Embeds, Embed{Embed: embed, TimestampNow: e.TimestampNow})
	}
	m.ShowEmbeds()
	return nil
}

// ShowEmbeds drops the suppress embeds flag from a message with embeds, which it would hide. Only a
// message without embeds can hide its link previews.
func (m *MessageWithActions) ShowEmbeds() {
	if len(m.Embeds) > 0 {
		m.Flags &^= discord.MessageFlagSuppressEmbeds
	}
}

// SendTime is the time of sending for a message: now for a new one, or the time the edited message
// was first sent, which its ID holds. Editing a message doesn't move its timestamp.
func SendTime(editedID common.NullID) time.Time {
	if editedID.Valid {
		return editedID.ID.Time()
	}
	return time.Now()
}

// DiscordEmbeds are the embeds to send to Discord, with sentAt as the timestamp of those that show
// the time of sending. Call it when the message is sent or edited, not when it is saved.
func (m MessageWithActions) DiscordEmbeds(sentAt time.Time) []discord.Embed {
	if m.Embeds == nil {
		return nil
	}
	t := sentAt.UTC()
	embeds := make([]discord.Embed, len(m.Embeds))
	for i, e := range m.Embeds {
		embeds[i] = e.Embed
		if e.TimestampNow {
			embeds[i].Timestamp = &t
		}
	}
	return embeds
}

// decodeError describes a value of the wrong type by its path in the message JSON, without the Go
// type and struct names encoding/json reports, which mean nothing to whoever wrote the message.
func decodeError(err error) error {
	var typeErr *json.UnmarshalTypeError
	if !errors.As(err, &typeErr) {
		return err
	}

	var path []string
	for _, part := range strings.Split(typeErr.Field, ".") {
		// Embedded structs show up by their type name, the decoder's own wrapper as "message".
		if part == "" || part == "message" || unicode.IsUpper(rune(part[0])) {
			continue
		}
		path = append(path, part)
	}
	if len(path) == 0 {
		return fmt.Errorf("the message must be a JSON object, got %s", typeErr.Value)
	}

	var want string
	switch typeErr.Type.Kind() {
	case reflect.String:
		want = "text"
	case reflect.Bool:
		want = "true or false"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		want = "a number"
	case reflect.Slice, reflect.Array:
		want = "a list"
	default:
		want = "an object"
	}
	return fmt.Errorf("%s must be %s, got %s", strings.Join(path, "."), want, typeErr.Value)
}

func (m MessageWithActions) ComponentsV2Enabled() bool {
	return m.Flags&(1<<15) != 0
}

// EditFlags are the flags to edit a message with. They turn it into a Components V2 one, which
// Discord needs to be told on edits too, and hide its link previews when the message says so.
// Sending them either way also shows embeds that were hidden in Discord, which an edit without
// flags leaves hidden.
func (m MessageWithActions) EditFlags() *discord.MessageFlags {
	flags := m.Flags & (discord.MessageFlagIsComponentsV2 | discord.MessageFlagSuppressEmbeds)
	return &flags
}

type ComponentWithActions struct {
	ID       int                   `json:"id,omitempty"`
	Type     discord.ComponentType `json:"type"`
	Disabled bool                  `json:"disabled,omitempty"`
	Spoiler  bool                  `json:"spoiler,omitempty"`

	// Action Row & Section & Container
	Components []ComponentWithActions `json:"components,omitempty"`

	// Button
	Style       discord.ButtonStyle     `json:"style,omitempty"`
	Label       string                  `json:"label,omitempty"`
	Emoji       *discord.ComponentEmoji `json:"emoji,omitempty"`
	URL         string                  `json:"url,omitempty"`
	ActionSetID string                  `json:"action_set_id,omitempty"`

	// Select Menu, and the user, role, mentionable and channel selects, which have no options and
	// carry their action set in ActionSetID.
	Placeholder string                             `json:"placeholder,omitempty"`
	MinValues   *int                               `json:"min_values,omitempty"`
	MaxValues   int                                `json:"max_values,omitempty"`
	Options     []ComponentSelectOptionWithActions `json:"options,omitempty"`
	// ResetSelection puts the select menu back to its placeholder after each use.
	ResetSelection bool `json:"reset_selection,omitempty"`

	// Section
	Accessory *ComponentWithActions `json:"accessory"`

	// Text Display
	Content string `json:"content,omitempty"`

	// Thumbnail
	Description string             `json:"description,omitempty"`
	Media       *UnfurledMediaItem `json:"media,omitempty"`
	Size        int                `json:"size,omitempty"`

	// Media Gallery & Collapsible
	Items []ComponentItem `json:"items,omitempty"`

	// File
	File *UnfurledMediaItem `json:"file,omitempty"`

	// Separator
	Divider *bool `json:"divider,omitempty"`
	Spacing int   `json:"spacing,omitempty"`

	// Container
	AccentColor int `json:"accent_color,omitempty"`

	// Overflow Menu. Its items are menu action items, which use the fields of a button: Style,
	// Label, Emoji, URL, Disabled and ActionSetID, and the Description.
	Groups []ComponentMenuGroup `json:"groups,omitempty"`
}

// ComponentMenuGroup is a group of items in an overflow menu, with an optional header.
type ComponentMenuGroup struct {
	Label      string                 `json:"label,omitempty"`
	Components []ComponentWithActions `json:"components"`
}

// SelectMenuCustomIDPrefix starts the custom ID of every select menu with actions. The handler can
// only tell from the custom ID that a select menu resets, so those carry
// ResetSelectMenuCustomIDPrefix instead.
const (
	SelectMenuCustomIDPrefix      = "action:options:"
	ResetSelectMenuCustomIDPrefix = SelectMenuCustomIDPrefix + "reset:"
)

// EntitySelectCustomIDPrefix starts the custom ID of every user, role, mentionable and channel
// select, followed by its action set ID. Ones that reset carry "reset:" in between, and a
// ":<nonce>" at the end once they have been reset. Action set IDs can't contain a colon.
const EntitySelectCustomIDPrefix = "action:entities:"

// EntitySelectCustomID is the custom ID of a user, role, mentionable or channel select. Discord
// keeps showing what was picked while the custom ID stays the same, so a select that resets is sent
// back with a new nonce each time. A select that hasn't been reset yet has no nonce.
func EntitySelectCustomID(actionSetID string, reset bool, nonce string) string {
	switch {
	case !reset:
		return EntitySelectCustomIDPrefix + actionSetID
	case nonce == "":
		return EntitySelectCustomIDPrefix + "reset:" + actionSetID
	default:
		return EntitySelectCustomIDPrefix + "reset:" + actionSetID + ":" + nonce
	}
}

// ParseEntitySelectCustomID is the reverse of EntitySelectCustomID, without the nonce. ok is false
// for the custom ID of anything else.
func ParseEntitySelectCustomID(customID string) (actionSetID string, reset bool, ok bool) {
	rest, ok := strings.CutPrefix(customID, EntitySelectCustomIDPrefix)
	if !ok {
		return "", false, false
	}
	if rest, reset = strings.CutPrefix(rest, "reset:"); reset {
		rest, _, _ = strings.Cut(rest, ":")
	}
	return rest, reset, true
}

// IsEntitySelect is whether the type is a select menu that picks users, roles or channels.
func IsEntitySelect(t discord.ComponentType) bool {
	switch t {
	case discord.ComponentTypeUserSelectMenu, discord.ComponentTypeRoleSelectMenu,
		discord.ComponentTypeMentionableSelectMenu, discord.ComponentTypeChannelSelectMenu:
		return true
	}
	return false
}

// Interactive is whether the component needs the bot to handle it, unlike a link button.
func (c ComponentWithActions) Interactive() bool {
	switch c.Type {
	case discord.ComponentTypeButton:
		return c.Style != discord.ButtonStyleLink
	case discord.ComponentTypeStringSelectMenu:
		return true
	case discord.ComponentTypeMenuActionItem:
		return discord.MenuActionItemStyle(c.Style) != discord.MenuActionItemStyleLink
	}
	return IsEntitySelect(c.Type)
}

type UnfurledMediaItem struct {
	URL string `json:"url"`
}

type ComponentSelectOptionWithActions struct {
	Label       string                  `json:"label"`
	Description string                  `json:"description"`
	Emoji       *discord.ComponentEmoji `json:"emoji"`
	Default     bool                    `json:"default"`
	ActionSetID string                  `json:"action_set_id"`
}

// ComponentItem is an item of a media gallery or a collapsible. Both use "items" in Discord's JSON,
// and only share the description.
type ComponentItem struct {
	Description string `json:"description,omitempty"`

	// Media Gallery
	Media   UnfurledMediaItem `json:"media,omitzero"`
	Spoiler bool              `json:"spoiler,omitempty"`

	// Collapsible
	Label      string                 `json:"label,omitempty"`
	Expanded   bool                   `json:"expanded,omitempty"`
	Components []ComponentWithActions `json:"components,omitempty"`
}

// Children is every component directly under the component: the components of an action row,
// section or container, the accessory of a section, the components of each collapsible item, and
// the items of an overflow menu.
func (c ComponentWithActions) Children() []ComponentWithActions {
	res := slices.Clone(c.Components)
	if c.Accessory != nil {
		res = append(res, *c.Accessory)
	}
	// Only the items of a collapsible have components, those of a media gallery don't.
	for _, item := range c.Items {
		res = append(res, item.Components...)
	}
	for _, group := range c.Groups {
		res = append(res, group.Components...)
	}
	return res
}

type ActionType int

const (
	ActionTypeTextResponse         ActionType = 1
	ActionTypeToggleRole           ActionType = 2
	ActionTypeAddRole              ActionType = 3
	ActionTypeRemoveRole           ActionType = 4
	ActionTypeSavedMessageResponse ActionType = 5
	ActionTypeTextDM               ActionType = 6
	ActionTypeSavedMessageDM       ActionType = 7
	ActionTypeTextEdit             ActionType = 8
	ActionTypeSavedMessageEdit     ActionType = 9
	ActionTypePermissionCheck      ActionType = 10
	ActionTypeTextChannel          ActionType = 11
	ActionTypeSavedMessageChannel  ActionType = 12
	// ActionTypeShowForm opens the form named by TargetID. Submitting it runs the form's own actions.
	ActionTypeShowForm ActionType = 13
	// ActionTypeForwardForm sends the answers of a submitted form to the URL in Text. Only the
	// actions of a form can have it.
	ActionTypeForwardForm ActionType = 14
	// ActionTypeCheckConditions stops the actions after it unless all of its Conditions pass. It
	// replaces ActionTypePermissionCheck, which keeps working for the actions that have it.
	ActionTypeCheckConditions ActionType = 15
)

type Action struct {
	Type                   ActionType `json:"type"`
	TargetID               string     `json:"target_id"`
	ChannelID              string     `json:"channel_id"`
	Text                   string     `json:"text"`
	Public                 bool       `json:"public"`
	AllowRoleMentions      bool       `json:"allow_role_mentions"`
	DisableDefaultResponse bool       `json:"disable_default_response"`
	Permissions            string     `json:"permissions"`
	RoleIDs                []string   `json:"role_ids"`
	// Message is what the saved message types respond with when the action carries the message
	// itself instead of naming a saved message in TargetID.
	Message *MessageWithActions `json:"message,omitempty"`
	// User is the member the role actions act on. Without it they act on whoever used the
	// component, command or form.
	User *UserRef `json:"user,omitempty"`
	// Conditions are what a Check Conditions action checks.
	Conditions []Condition `json:"conditions,omitempty"`
}

type ActionSet struct {
	Actions []Action `json:"actions"`
	// Variables picks the engine for the texts of the actions. The action sets of a message take
	// the message's, see parser.CreateActionsForMessage. A saved message an action responds with
	// uses its own.
	Variables Variables `json:"variables,omitempty"`
}

// VariablesOfActionSets is the engine of the message that the action sets were sent with. They
// all took the message's, see parser.CreateActionsForMessage, so a restored message gets it back.
func VariablesOfActionSets(sets map[string]ActionSet) Variables {
	for _, set := range sets {
		return set.Variables
	}
	return VariablesLegacy
}

type ActionDerivedPermissions struct {
	UserID             common.ID   `json:"user_id"`
	GuildIsOwner       bool        `json:"guild_is_owner"`
	GuildPermissions   uint64      `json:"guild_permissions"`
	ChannelPermissions uint64      `json:"channel_permissions"`
	AllowedRoleIDs     []common.ID `json:"lower_role_ids"`
}

// ParsePermissions reads a permission bit set as Discord writes it. It has to name at least one
// permission Discord knows.
func ParsePermissions(raw string) (discord.Permissions, error) {
	perms, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || perms == 0 {
		return 0, errors.New("needs at least one permission")
	}
	if discord.Permissions(perms)&^discord.PermissionsAll != 0 {
		return 0, errors.New("has unknown permissions")
	}
	return discord.Permissions(perms), nil
}

func (a *ActionDerivedPermissions) HasChannelPermission(permission discord.Permissions) bool {
	perms := discord.Permissions(a.ChannelPermissions)
	return a.GuildIsOwner || perms.Has(discord.PermissionAdministrator) || perms.Has(permission)
}

func (a *ActionDerivedPermissions) HasGuildPermission(permission discord.Permissions) bool {
	perms := discord.Permissions(a.GuildPermissions)
	return a.GuildIsOwner || perms.Has(discord.PermissionAdministrator) || perms.Has(permission)
}

func (a *ActionDerivedPermissions) CanManageRole(roleID common.ID) bool {
	if a.GuildIsOwner {
		return true
	}

	return a.HasGuildPermission(discord.PermissionManageRoles) && slices.Contains(a.AllowedRoleIDs, roleID)
}

// CanSendToOtherChannels reports whether the creator may make actions send messages to other
// channels. Only server level permissions count, so a channel overwrite can't grant or take it away.
func (a *ActionDerivedPermissions) CanSendToOtherChannels() bool {
	return a.HasGuildPermission(discord.PermissionManageWebhooks)
}
