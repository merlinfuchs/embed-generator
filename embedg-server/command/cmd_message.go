package command

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/variables"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

func (g *CommandHandler) handleMessageRestoreCommand(e *handler.CommandEvent) error {
	message, err := g.getMessageFromCommand(e)
	if err != nil {
		return err
	} else if message == nil {
		return nil
	}

	messageDump, err := g.dumpMessage(e.Ctx, message)
	if err != nil {
		return fmt.Errorf("failed to dump message: %w", err)
	}

	msg, err := g.sharedMessageStore.CreateSharedMessage(e.Ctx, model.SharedMessage{
		ID:        common.InternalID(),
		CreatedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(time.Hour * 24),
		Data:      messageDump,
	})
	if err != nil {
		return fmt.Errorf("failed to create shared message: %w", err)
	}

	url := fmt.Sprintf("%s/editor/share/%s", g.config.AppPublicURL, msg.ID)
	return e.CreateMessage(discord.MessageCreate{
		Content: fmt.Sprintf("Click this link to restore the message: [message.style](<%s>)", url),
		Flags:   discord.MessageFlagEphemeral,
	})
}

func (g *CommandHandler) handleMessageRestoreContextCommand(e *handler.CommandEvent) error {
	data := e.MessageCommandInteractionData()
	message := data.TargetMessage()

	messageDump, err := g.dumpMessage(e.Ctx, &message)
	if err != nil {
		return fmt.Errorf("failed to dump message: %w", err)
	}

	msg, err := g.sharedMessageStore.CreateSharedMessage(e.Ctx, model.SharedMessage{
		ID:        common.InternalID(),
		CreatedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(time.Hour * 24),
		Data:      messageDump,
	})
	if err != nil {
		return fmt.Errorf("failed to create shared message: %w", err)
	}

	url := fmt.Sprintf("%s/editor/share/%s", g.config.AppPublicURL, msg.ID)
	return e.CreateMessage(discord.MessageCreate{
		Content: fmt.Sprintf("Click this link to restore the message: [message.style](<%s>)", url),
		Flags:   discord.MessageFlagEphemeral,
	})
}

func (g *CommandHandler) handleMessageDumpCommand(e *handler.CommandEvent) error {
	message, err := g.getMessageFromCommand(e)
	if err != nil {
		return err
	} else if message == nil {
		return nil
	}

	messageDump, err := g.dumpMessage(e.Ctx, message)
	if err != nil {
		return fmt.Errorf("failed to dump message: %w", err)
	}

	return e.CreateMessage(messageDumpResponse(messageDump))
}

func (g *CommandHandler) handleMessageDumpContextCommand(e *handler.CommandEvent) error {
	data := e.MessageCommandInteractionData()
	message := data.TargetMessage()

	messageDump, err := g.dumpMessage(e.Ctx, &message)
	if err != nil {
		return fmt.Errorf("failed to dump message: %w", err)
	}

	return e.CreateMessage(messageDumpResponse(messageDump))
}

var messageURLRegex = regexp.MustCompile(`https?://(?:canary\.|ptb\.)?discord(?:app)?\.com/channels/[0-9]+/([0-9]+)/([0-9]+)`)

func (g *CommandHandler) getMessageFromCommand(e *handler.CommandEvent) (*discord.Message, error) {
	messageIDOrURL := e.SlashCommandInteractionData().String("message_id_or_url")

	channelID := e.Channel().ID()
	var messageID common.ID

	match := messageURLRegex.FindStringSubmatch(messageIDOrURL)
	if match != nil {
		channelID, _ = snowflake.Parse(match[1])
		messageID, _ = snowflake.Parse(match[2])

		channel, err := g.guildState.Channel(e.Ctx, channelID)
		if err != nil {
			return nil, e.CreateMessage(discord.MessageCreate{
				Content: "The message belongs to a channel that the bot doesn't have access to.",
				Flags:   discord.MessageFlagEphemeral,
			})
		}

		if channel.GuildID() != *e.GuildID() {
			return nil, e.CreateMessage(discord.MessageCreate{
				Content: "The channel doesn't belong to this server.",
				Flags:   discord.MessageFlagEphemeral,
			})
		}

		// The message is fetched with the bot token, which sees every channel the bot is in, so
		// the invoking member's own access to that channel has to be checked here. Without this
		// any member could read a private channel by passing its message link.
		member := e.Member()
		if member == nil {
			return nil, e.CreateMessage(discord.MessageCreate{
				Content: "This command can only be used in a server.",
				Flags:   discord.MessageFlagEphemeral,
			})
		}

		permissions, err := g.accessManager.ComputeMemberPermissionsForChannel(e.Ctx, member.Member, channelID)
		if err != nil {
			return nil, fmt.Errorf("failed to compute member permissions: %w", err)
		}

		if !permissions.Has(discord.PermissionViewChannel, discord.PermissionReadMessageHistory) {
			return nil, e.CreateMessage(discord.MessageCreate{
				Content: "You don't have access to the channel that message is in.",
				Flags:   discord.MessageFlagEphemeral,
			})
		}
	} else {
		var err error
		messageID, err = snowflake.Parse(messageIDOrURL)
		if err != nil {
			return nil, e.CreateMessage(discord.MessageCreate{
				Content: "That isn't a message ID or message link. Right click the message and use **Copy Message Link** or **Copy Message ID**.",
				Flags:   discord.MessageFlagEphemeral,
			})
		}
	}

	message, err := g.rest.GetMessage(channelID, messageID, rest.WithCtx(e.Ctx))
	if err != nil {
		if common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownMessage) {
			return nil, e.CreateMessage(discord.MessageCreate{
				Content: "Message not found.",
				Flags:   discord.MessageFlagEphemeral,
			})
		}

		return nil, fmt.Errorf("failed to get message: %w", err)
	}

	return message, nil
}

func messageDumpResponse(messageDump json.RawMessage) discord.MessageCreate {
	return discord.MessageCreate{
		Content: "Here's the message as JSON. Paste it into the JSON Code view in the editor to edit it.",
		Files: []*discord.File{{
			Name:   "message.json",
			Reader: bytes.NewReader(messageDump),
		}},
		Flags: discord.MessageFlagEphemeral,
	}
}

func (g *CommandHandler) dumpMessage(ctx context.Context, message *discord.Message) (json.RawMessage, error) {
	components, err := g.actionParser.UnparseMessageComponents(message.Components)
	if err != nil {
		return nil, fmt.Errorf("failed to unparse message components: %w", err)
	}

	actionSets, err := g.actionParser.RetrieveActionsForMessage(ctx, message.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve actions for message: %w", err)
	}

	data := actions.MessageWithActions{
		Username:   message.Author.Username,
		AvatarURL:  message.Author.EffectiveAvatarURL(discord.WithSize(1024)),
		Content:    message.Content,
		Embeds:     actions.EmbedsFromDiscord(message.Embeds),
		Components: components,
		Actions:    actionSets,
		Variables:  actions.VariablesOfActionSets(actionSets),
		// The other flags describe the message as it is now, like it being silent.
		Flags: message.Flags & (discord.MessageFlagIsComponentsV2 | discord.MessageFlagSuppressEmbeds),
	}
	if data.Variables == actions.VariablesExpr {
		// The texts are what was sent, which has to send the same again.
		variables.EscapeMessage(&data)
	}
	data.ShowEmbeds()
	return json.MarshalIndent(data, "", "  ")
}
