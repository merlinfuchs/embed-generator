package command

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
	"github.com/merlinfuchs/embed-generator/embedg-server/audit"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/webhook"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

// webhookLookupTimeout bounds asking Discord for a webhook, since disgo waits out rate limits.
const webhookLookupTimeout = 10 * time.Second

// settingsTab is a Server Settings tab a reply links to. The zero value links nowhere.
type settingsTab struct {
	path  string
	label string
}

var (
	auditLogTab = settingsTab{path: "audit-log", label: "Open Audit Log"}
	webhooksTab = settingsTab{path: "webhooks", label: "Open Webhooks"}
)

func (g *CommandHandler) handleWhoSentThisContextCommand(e *handler.CommandEvent) error {
	member := e.Member()
	if member == nil || member.Permissions&(discord.PermissionManageMessages|discord.PermissionManageWebhooks|discord.PermissionAdministrator) == 0 {
		return e.CreateMessage(discord.MessageCreate{
			Content: "You need the Manage Messages or Manage Webhooks permission to see who sent a message.",
			Flags:   discord.MessageFlagEphemeral,
		})
	}

	// Asking Discord for the webhook can take longer than the 3 seconds a reply has.
	if err := e.DeferCreateMessage(true); err != nil {
		return err
	}

	guildID := *e.GuildID()
	content, tab, err := g.whoSent(e.Ctx, guildID, e.MessageCommandInteractionData().TargetMessage())
	if err != nil {
		return err
	}

	res := discord.MessageUpdate{
		Content:         &content,
		AllowedMentions: &discord.AllowedMentions{},
	}
	// The tabs are only open to the owner and administrators, who have every permission.
	if tab.path != "" && member.Permissions.Has(discord.PermissionAdministrator) {
		res.Components = &[]discord.LayoutComponent{discord.NewActionRow(
			discord.NewLinkButton(tab.label, fmt.Sprintf("%s/settings/%s?guild=%s", g.config.AppPublicURL, tab.path, guildID)),
		)}
	}
	_, err = e.UpdateInteractionResponse(res)
	return err
}

// whoSent answers who sent the message and which Server Settings tab tells more.
func (g *CommandHandler) whoSent(ctx context.Context, guildID common.ID, message discord.Message) (string, settingsTab, error) {
	if meta := message.InteractionMetadata; meta != nil {
		action := "using a command"
		switch meta.Type {
		case discord.InteractionTypeComponent:
			action = "using a button or select menu"
		case discord.InteractionTypeModalSubmit:
			action = "submitting a form"
		}
		return fmt.Sprintf("This is <@%s>'s reply to <@%s> %s.", message.Author.ID, meta.User.ID, action), settingsTab{}, nil
	}
	if message.WebhookID == nil {
		return "This message didn't come through a webhook, so the name above it is who sent it.", settingsTab{}, nil
	}
	if message.Flags.Has(discord.MessageFlagIsCrosspost) {
		return "This was published in an announcement channel this server follows, so it was sent in another server.", settingsTab{}, nil
	}

	features, err := g.planStore.GetPlanFeaturesForGuild(ctx, guildID)
	if err != nil {
		return "", settingsTab{}, err
	}
	since := time.Now().UTC().AddDate(0, 0, -audit.VisibleDays(features))
	entries, err := g.auditLogStore.ListMessageAuditLogEntries(ctx, guildID, message.ID, since)
	if err != nil {
		return "", settingsTab{}, err
	}
	if len(entries) != 0 {
		return describeMessageEntries(entries), auditLogTab, nil
	}

	// Discord sets the application on messages from webhooks an application owns.
	if message.ApplicationID != nil {
		ours, err := g.isEmbedGeneratorApp(ctx, guildID, *message.ApplicationID)
		if err != nil {
			return "", settingsTab{}, err
		}
		if ours {
			return "Sent through Embed Generator. The sender isn't known.", settingsTab{}, nil
		}
	}

	hook, err := g.guildWebhookStore.GetGuildWebhook(ctx, guildID, *message.WebhookID)
	if errors.Is(err, store.ErrNotFound) {
		// The webhook may be older than the tracking, which never looked at webhooks from before.
		lookupCtx, cancel := context.WithTimeout(ctx, webhookLookupTimeout)
		hook, err = g.webhookManager.LookupWebhook(lookupCtx, message.ChannelID, *message.WebhookID)
		cancel()
	}
	switch {
	case errors.Is(err, webhook.ErrChannelNotFound):
		return "This came through a webhook. Embed Generator can't see this channel, so it can't look up who created the webhook.", settingsTab{}, nil
	case common.IsDiscordMissingPermissions(err):
		return "This came through a webhook. Embed Generator needs the Manage Webhooks permission to see who created it.", settingsTab{}, nil
	case err != nil:
		return "", settingsTab{}, err
	case hook == nil:
		return "This came through a webhook that's been deleted. Who created it isn't known.", settingsTab{}, nil
	}
	return describeWebhook(*hook), webhooksTab, nil
}

// isEmbedGeneratorApp reports whether appID is the bot's or the server's custom bot's. The Audit
// Log tab leaves out the same applications' webhooks in ListAuditLogEntries.
func (g *CommandHandler) isEmbedGeneratorApp(ctx context.Context, guildID common.ID, appID common.ID) (bool, error) {
	if appID == g.appContext.ApplicationID() {
		return true, nil
	}
	customBot, err := g.customBotStore.GetCustomBotByGuildID(ctx, guildID)
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return customBot.ApplicationID == appID, nil
}

// describeMessageEntries says who sent and who last edited a message, from its latest send and
// edit entries.
func describeMessageEntries(entries []model.AuditLogEntry) string {
	lines := make([]string, len(entries))
	for i, entry := range entries {
		verb := "sent this"
		if entry.Action == model.AuditLogActionEdited {
			verb = "last edited this"
		}

		subject := fmt.Sprintf("<@%s>", entry.UserID)
		var how string
		switch entry.Data.Source {
		case model.MessageSourceDashboard:
			how = " from the dashboard"
		case model.MessageSourceEmbedCommand:
			how = " with /embed"
		case model.MessageSourceScheduledMessage:
			subject = "A scheduled message from " + subject
		case model.MessageSourceScheduledTest:
			how = " as a test of a scheduled message"
		}
		lines[i] = fmt.Sprintf("%s %s%s on <t:%d:f>.", subject, verb, how, entry.CreatedAt.Unix())
	}
	return strings.Join(lines, "\n")
}

// describeWebhook says which webhook a message came through and who created it.
func describeWebhook(webhook model.GuildWebhook) string {
	name := escapeMarkdown(webhook.Name)
	res := fmt.Sprintf("This came through the webhook **%s**. Who created it isn't known.", name)
	if webhook.CreatorID.Valid {
		res = fmt.Sprintf("This came through the webhook **%s**, which <@%s> created on <t:%d:D>.", name, webhook.CreatorID.ID, webhook.CreatedAt.Unix())
	}
	if webhook.DeletedAt.Valid {
		res += " The webhook has been deleted since."
	}
	return res
}

// markdownEscaper keeps a webhook's name from formatting the reply or showing up as a mention.
var markdownEscaper = strings.NewReplacer(
	`\`, `\\`, "*", `\*`, "_", `\_`, "~", `\~`, "`", "\\`", "|", `\|`, "<", `\<`, "[", `\[`, "]", `\]`,
)

func escapeMarkdown(s string) string {
	return markdownEscaper.Replace(s)
}
