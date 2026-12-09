package variables

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/guildstate"
)

// errNotAvailable is the error of a lazy field of an env that wasn't built with a source, like
// the zero value fetchField reads the fields of a nil env from.
var errNotAvailable = errors.New("not available here")

// The created fields follow Discohook's names, so its placeholders work unchanged.
type createdFields struct {
	CreatedAt       int64  `expr:"created_at" desc:"Unix timestamp in seconds"`
	Created         string `expr:"created" desc:"The date, shown in the reader's timezone"`
	CreatedRelative string `expr:"created_relative" desc:"Like 3 years ago"`
	CreatedLong     string `expr:"created_long" desc:"The date and time, shown in the reader's timezone"`
}

func newCreatedFields(id snowflake.ID) createdFields {
	unix := id.Time().Unix()
	return createdFields{
		CreatedAt:       unix,
		Created:         discord.FormattedTimestampMention(unix, discord.TimestampStyleShortDate),
		CreatedRelative: discord.FormattedTimestampMention(unix, discord.TimestampStyleRelative),
		CreatedLong:     discord.FormattedTimestampMention(unix, discord.TimestampStyleLongDateTime),
	}
}

// UserEnv is a user, or a member of the server with the fields of members filled in.
type UserEnv struct {
	ID               string `expr:"id"`
	Username         string `expr:"username"`
	Name             string `expr:"name" desc:"Same as username"`
	DisplayName      string `expr:"display_name" desc:"The display name of the account, or the username without one"`
	Discriminator    string `expr:"discriminator" desc:"0 for accounts without one"`
	Tag              string `expr:"tag" desc:"The username, with #discriminator for accounts that still have one"`
	Mention          string `expr:"mention" desc:"Shows as @name"`
	AvatarURL        string `expr:"avatar_url" desc:"The avatar in the server, or the default avatar without one"`
	DefaultAvatarURL string `expr:"default_avatar_url"`
	BannerURL        string `expr:"banner_url" desc:"Empty if the user has no banner"`
	Bot              bool   `expr:"bot"`
	createdFields

	// The fields below are only filled for members of a server, and empty otherwise.
	Nick     string     `expr:"nick" desc:"The nickname in the server, empty without one"`
	JoinedAt int64      `expr:"joined_at" desc:"When the user joined the server, as a Unix timestamp in seconds"`
	RoleIDs  []string   `expr:"role_ids" desc:"The IDs, separated by commas"`
	Roles    []*RoleEnv `expr:"roles" desc:"Shows as role mentions, separated by commas"`
}

func (u UserEnv) String() string {
	return u.Mention
}

func newUserEnv(user discord.User) *UserEnv {
	displayName := user.Username
	if user.GlobalName != nil && *user.GlobalName != "" {
		displayName = *user.GlobalName
	}

	tag := user.Username
	if user.Discriminator != "" && user.Discriminator != "0" {
		tag += "#" + user.Discriminator
	}

	discriminator := user.Discriminator
	if discriminator == "" {
		discriminator = "0"
	}

	env := &UserEnv{
		ID:               user.ID.String(),
		Username:         user.Username,
		Name:             user.Username,
		DisplayName:      displayName,
		Discriminator:    discriminator,
		Tag:              tag,
		Mention:          user.Mention(),
		AvatarURL:        user.EffectiveAvatarURL(discord.WithSize(512)),
		DefaultAvatarURL: user.DefaultAvatarURL(discord.WithSize(512)),
		Bot:              user.Bot,
		createdFields:    newCreatedFields(user.ID),
		RoleIDs:          []string{},
		Roles:            []*RoleEnv{},
	}
	if banner := user.BannerURL(discord.WithSize(1024)); banner != nil {
		env.BannerURL = *banner
	}
	return env
}

func newMemberEnv(src Source, guildID common.ID, member discord.Member) *UserEnv {
	env := newUserEnv(member.User)
	env.AvatarURL = member.EffectiveAvatarURL(discord.WithSize(512))

	if member.Nick != nil {
		env.Nick = *member.Nick
	}
	if member.JoinedAt != nil {
		env.JoinedAt = member.JoinedAt.Unix()
	}

	env.RoleIDs = make([]string, len(member.RoleIDs))
	env.Roles = make([]*RoleEnv, len(member.RoleIDs))
	for i, roleID := range member.RoleIDs {
		env.RoleIDs[i] = roleID.String()
		env.Roles[i] = newRoleEnv(src, guildID, roleID, nil)
	}
	return env
}

// ServerEnv is a server. Only its ID is known up front, everything else is fetched when a
// placeholder reads it.
type ServerEnv struct {
	state func() (*guildstate.State, error)
	// guild is known up front by some callers, which saves the fetch for its own fields.
	guild *discord.Guild

	ID string `expr:"id"`
	createdFields
}

type serverLazyFields struct {
	Name        string `expr:"name"`
	Description string `expr:"description"`
	IconURL     string `expr:"icon_url" desc:"Empty if the server has no icon"`
	BannerURL   string `expr:"banner_url" desc:"Empty if the server has no banner"`
	MemberCount int    `expr:"member_count" desc:"An estimate from Discord"`
	Members     int    `expr:"members" desc:"Same as member_count"`
	BoostCount  int    `expr:"boost_count"`
	Boosts      int    `expr:"boosts" desc:"Same as boost_count"`
	BoostLevel  int    `expr:"boost_level" desc:"0 to 3"`
}

func newServerEnv(src Source, guildID common.ID, guild *discord.Guild) *ServerEnv {
	return &ServerEnv{
		state: sync.OnceValues(func() (*guildstate.State, error) {
			return src.guild(guildID)
		}),
		guild: guild,

		ID:            guildID.String(),
		createdFields: newCreatedFields(guildID),
	}
}

func (s ServerEnv) lazyFields() any {
	return serverLazyFields{}
}

func (s ServerEnv) lazyField(name string) (any, bool, error) {
	switch name {
	case "member_count", "members":
		if s.state == nil {
			return nil, true, errNotAvailable
		}
		state, err := s.state()
		if err != nil {
			return nil, true, err
		}
		return state.ApproximateMemberCount, true, nil
	case "name", "description", "icon_url", "banner_url", "boost_count", "boosts", "boost_level":
	default:
		return nil, false, nil
	}

	guild, err := s.fetchGuild()
	if err != nil {
		return nil, true, err
	}

	switch name {
	case "name":
		return guild.Name, true, nil
	case "description":
		return deref(guild.Description), true, nil
	case "icon_url":
		return deref(guild.IconURL(discord.WithSize(512))), true, nil
	case "banner_url":
		return deref(guild.BannerURL(discord.WithSize(1024))), true, nil
	case "boost_count", "boosts":
		return guild.PremiumSubscriptionCount, true, nil
	default:
		return int(guild.PremiumTier), true, nil
	}
}

func (s ServerEnv) fetchGuild() (*discord.Guild, error) {
	if s.guild != nil {
		return s.guild, nil
	}
	if s.state == nil {
		return nil, errNotAvailable
	}
	state, err := s.state()
	if err != nil {
		return nil, err
	}
	return &state.Guild, nil
}

// String is the name, or the ID if the server can't be fetched.
func (s ServerEnv) String() string {
	guild, err := s.fetchGuild()
	if err != nil {
		return s.ID
	}
	return guild.Name
}

// ChannelEnv is a channel. Its name and topic are fetched when a placeholder reads them, unless
// they are known up front.
type ChannelEnv struct {
	channel func() (discord.GuildChannel, error)
	// name is known up front for channels picked in a command argument.
	name string

	ID      string `expr:"id"`
	Mention string `expr:"mention" desc:"Shows as #name"`
}

type channelLazyFields struct {
	Name  string `expr:"name"`
	Topic string `expr:"topic" desc:"Empty if the channel has no topic"`
}

func newChannelEnv(src Source, channelID common.ID, channel discord.GuildChannel) *ChannelEnv {
	return &ChannelEnv{
		channel: sync.OnceValues(func() (discord.GuildChannel, error) {
			if channel != nil {
				return channel, nil
			}
			return src.channel(channelID)
		}),

		ID:      channelID.String(),
		Mention: discord.ChannelMention(channelID),
	}
}

func (c ChannelEnv) lazyFields() any {
	return channelLazyFields{}
}

func (c ChannelEnv) lazyField(name string) (any, bool, error) {
	switch name {
	case "name", "topic":
	default:
		return nil, false, nil
	}

	if name == "name" && c.name != "" {
		return c.name, true, nil
	}
	if c.channel == nil {
		return nil, true, errNotAvailable
	}
	channel, err := c.channel()
	if err != nil {
		return nil, true, err
	}

	if name == "name" {
		return channel.Name(), true, nil
	}
	if text, ok := channel.(discord.GuildTextChannel); ok {
		return deref(text.Topic()), true, nil
	}
	return "", true, nil
}

func (c ChannelEnv) String() string {
	return c.Mention
}

// RoleEnv is a role. Its name and color are fetched when a placeholder reads them, unless they
// are known up front.
type RoleEnv struct {
	role func() (*discord.Role, error)

	ID      string `expr:"id"`
	Mention string `expr:"mention" desc:"Shows as @role"`
}

type roleLazyFields struct {
	Name  string `expr:"name"`
	Color string `expr:"color" desc:"Like #5865f2, empty if the role has no color"`
}

func newRoleEnv(src Source, guildID common.ID, roleID common.ID, role *discord.Role) *RoleEnv {
	return &RoleEnv{
		role: sync.OnceValues(func() (*discord.Role, error) {
			if role != nil {
				return role, nil
			}
			state, err := src.guild(guildID)
			if err != nil {
				return nil, err
			}
			found, ok := state.Role(roleID)
			if !ok {
				return nil, fmt.Errorf("role %s not found", roleID)
			}
			return &found, nil
		}),

		ID:      roleID.String(),
		Mention: discord.RoleMention(roleID),
	}
}

func (r RoleEnv) lazyFields() any {
	return roleLazyFields{}
}

func (r RoleEnv) lazyField(name string) (any, bool, error) {
	switch name {
	case "name", "color":
	default:
		return nil, false, nil
	}

	if r.role == nil {
		return nil, true, errNotAvailable
	}
	role, err := r.role()
	if err != nil {
		return nil, true, err
	}

	if name == "name" {
		return role.Name, true, nil
	}
	if role.Color == 0 {
		return "", true, nil
	}
	return fmt.Sprintf("#%06x", role.Color), true, nil
}

func (r RoleEnv) String() string {
	return r.Mention
}

// CommandEnv is the command a custom command action runs for.
type CommandEnv struct {
	ID      string `expr:"id"`
	Name    string `expr:"name" desc:"The name, with the names of the subcommand and its group after it"`
	Mention string `expr:"mention" desc:"Shows as /name, which members can click to use the command"`
}

func newCommandEnv(data discord.ApplicationCommandInteractionData) *CommandEnv {
	path := []string{data.CommandName()}
	if slash, ok := data.(discord.SlashCommandInteractionData); ok {
		if slash.SubCommandGroupName != nil {
			path = append(path, *slash.SubCommandGroupName)
		}
		if slash.SubCommandName != nil {
			path = append(path, *slash.SubCommandName)
		}
	}
	name := strings.Join(path, " ")

	return &CommandEnv{
		ID:      data.CommandID().String(),
		Name:    name,
		Mention: discord.SlashCommandMention(data.CommandID(), name),
	}
}

func (c CommandEnv) String() string {
	return c.Mention
}

// AttachmentEnv is a file uploaded in a command argument.
type AttachmentEnv struct {
	ID       string `expr:"id"`
	URL      string `expr:"url"`
	Filename string `expr:"filename"`
	Size     int    `expr:"size" desc:"In bytes"`
}

func newAttachmentEnv(attachment discord.Attachment) *AttachmentEnv {
	return &AttachmentEnv{
		ID:       attachment.ID.String(),
		URL:      attachment.URL,
		Filename: attachment.Filename,
		Size:     attachment.Size,
	}
}

func (a AttachmentEnv) String() string {
	return a.URL
}

// args returns the arguments of a slash command by name. Users, channels, roles and attachments
// are envs, the rest are plain values.
func args(src Source, guildID common.ID, data discord.SlashCommandInteractionData) map[string]any {
	res := make(map[string]any, len(data.Options))
	for name, option := range data.Options {
		if value := argValue(src, guildID, data.Resolved, option); value != nil {
			res[name] = value
		}
	}
	return res
}

func argValue(src Source, guildID common.ID, resolved discord.ResolvedData, option discord.SlashCommandOption) any {
	switch option.Type {
	case discord.ApplicationCommandOptionTypeString:
		return option.String()
	case discord.ApplicationCommandOptionTypeInt:
		return option.Int()
	case discord.ApplicationCommandOptionTypeFloat:
		return option.Float()
	case discord.ApplicationCommandOptionTypeBool:
		return option.Bool()
	case discord.ApplicationCommandOptionTypeUser:
		return resolvedUser(src, guildID, resolved, option.Snowflake())
	case discord.ApplicationCommandOptionTypeMentionable:
		id := option.Snowflake()
		if role, ok := resolved.Roles[id]; ok {
			return newRoleEnv(src, guildID, id, &role)
		}
		return resolvedUser(src, guildID, resolved, id)
	case discord.ApplicationCommandOptionTypeRole:
		id := option.Snowflake()
		var role *discord.Role
		if r, ok := resolved.Roles[id]; ok {
			role = &r
		}
		return newRoleEnv(src, guildID, id, role)
	case discord.ApplicationCommandOptionTypeChannel:
		id := option.Snowflake()
		env := newChannelEnv(src, id, nil)
		if channel, ok := resolved.Channels[id]; ok {
			env.name = channel.Name
		}
		return env
	case discord.ApplicationCommandOptionTypeAttachment:
		id := option.Snowflake()
		attachment, ok := resolved.Attachments[id]
		if !ok {
			attachment = discord.Attachment{ID: id}
		}
		return newAttachmentEnv(attachment)
	}
	return nil
}

// resolvedUser is a member if Discord sent the member along, which it does for members of the
// server.
func resolvedUser(src Source, guildID common.ID, resolved discord.ResolvedData, id common.ID) *UserEnv {
	user, ok := resolved.Users[id]
	if !ok {
		user = discord.User{ID: id}
	}

	if member, ok := resolved.Members[id]; ok {
		member.User = user
		return newMemberEnv(src, guildID, member.Member)
	}
	return newUserEnv(user)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
