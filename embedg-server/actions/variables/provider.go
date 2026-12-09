package variables

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
)

// Provider adds the variables of one context to the env. A variable that a context doesn't have
// is left out, so a placeholder using it stays as written.
type Provider func(env Env)

// NewInteractionProvider adds the user who used a component or command, the server and channel
// it was used in, and for commands the command and its arguments. member is the same as user,
// for Discohook's names.
func NewInteractionProvider(src Source, interaction discord.Interaction) Provider {
	return func(env Env) {
		guildID := interaction.GuildID()

		var user *UserEnv
		if member := interaction.Member(); member != nil && guildID != nil {
			user = newMemberEnv(src, *guildID, member.Member)
		} else {
			user = newUserEnv(interaction.User())
		}
		env["user"] = user
		env["member"] = user

		if guildID != nil {
			env["server"] = newServerEnv(src, *guildID, nil)

			// The interaction payload already carries the channel, so the common case costs no
			// fetch.
			channel := interaction.Channel()
			guildChannel, _ := channel.MessageChannel.(discord.GuildChannel)
			env["channel"] = newChannelEnv(src, channel.ID(), guildChannel)
		}

		command, ok := interaction.(discord.ApplicationCommandInteraction)
		if !ok {
			return
		}
		env["command"] = newCommandEnv(command.Data)
		if slash, ok := command.Data.(discord.SlashCommandInteractionData); ok && guildID != nil {
			env["args"] = args(src, *guildID, slash)
		}
	}
}

// NewGuildProvider adds the server. guild may be nil, then it's fetched if a placeholder needs it.
func NewGuildProvider(src Source, guildID common.ID, guild *discord.Guild) Provider {
	return func(env Env) {
		env["server"] = newServerEnv(src, guildID, guild)
	}
}

// NewChannelProvider adds the channel. channel may be nil, then it's fetched if a placeholder
// needs it.
func NewChannelProvider(src Source, channelID common.ID, channel discord.GuildChannel) Provider {
	return func(env Env) {
		env["channel"] = newChannelEnv(src, channelID, channel)
	}
}

// NewFormProvider adds what was submitted in a form by the key of each field, like
// {form.reason}. For a field that picks users, roles or channels that is their mentions, and
// their IDs are in {form_ids.key}, separated by spaces.
func NewFormProvider(values map[string]string, ids map[string]string) Provider {
	return func(env Env) {
		env["form"] = values
		env["form_ids"] = ids
	}
}

// NewSelectProvider adds what was picked in a user, role, mentionable or channel select as
// {selected}, the mentions, and {selected_ids}, both separated by spaces.
func NewSelectProvider(mentions string, ids string) Provider {
	return func(env Env) {
		env["selected"] = mentions
		env["selected_ids"] = ids
	}
}

// NewMemberProvider adds a member as user and member, like the one who used a component. The
// editor's preview shows the logged in user with it.
func NewMemberProvider(src Source, guildID common.ID, member discord.Member) Provider {
	return func(env Env) {
		user := newMemberEnv(src, guildID, member)
		env["user"] = user
		env["member"] = user
	}
}
