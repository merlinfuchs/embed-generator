package custom_bots

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/disgoorg/disgo/discord"
	disrest "github.com/disgoorg/disgo/rest"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/discordgo"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/audit"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/embedg/rest"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

func (h *CustomBotsHandler) HandleListCustomCommands(c *fiber.Ctx) error {
	guildID, err := handlers.QueryID(c, "guild_id")
	if err != nil {
		return err
	}

	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityCustomBot); err != nil {
		return err
	}

	commands, err := h.customCommandStore.GetCustomCommands(c.UserContext(), guildID)
	if err != nil {
		return err
	}

	res := make([]wire.CustomCommandWire, 0, len(commands))
	for _, cmd := range commands {
		var parameters []wire.CustomCommandParameterWire
		err := json.Unmarshal(cmd.Parameters, &parameters)
		if err != nil {
			return fmt.Errorf("Failed to unmarshal command parameters: %w", err)
		}

		res = append(res, wire.CustomCommandWire{
			ID:                       cmd.ID,
			Name:                     cmd.Name,
			Description:              cmd.Description,
			Enabled:                  cmd.Enabled,
			Parameters:               parameters,
			Actions:                  cmd.Actions,
			DefaultMemberPermissions: wire.CommandPermissionsWire(cmd.DefaultMemberPermissions),
			CreatedAt:                cmd.CreatedAt,
			UpdatedAt:                cmd.UpdatedAt,
			DeployedAt:               cmd.DeployedAt,
		})
	}

	return c.JSON(wire.CustomCommandsListResponseWire{
		Success: true,
		Data:    res,
	})
}

func (h *CustomBotsHandler) HandleGetCustomCommand(c *fiber.Ctx) error {
	guildID, err := handlers.QueryID(c, "guild_id")
	if err != nil {
		return err
	}

	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityCustomBot); err != nil {
		return err
	}

	command, err := h.customCommandStore.GetCustomCommand(c.UserContext(), guildID, c.Params("commandID"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return handlers.NotFound("command_not_found", "No command found with this ID")
		}
		return err
	}

	var parameters []wire.CustomCommandParameterWire
	err = json.Unmarshal(command.Parameters, &parameters)
	if err != nil {
		return fmt.Errorf("Failed to unmarshal command parameters: %w", err)
	}

	return c.JSON(wire.CustomCommandGetResponseWire{
		Success: true,
		Data: wire.CustomCommandWire{
			ID:                       command.ID,
			Name:                     command.Name,
			Description:              command.Description,
			Enabled:                  command.Enabled,
			Parameters:               parameters,
			Actions:                  command.Actions,
			DefaultMemberPermissions: wire.CommandPermissionsWire(command.DefaultMemberPermissions),
			CreatedAt:                command.CreatedAt,
			UpdatedAt:                command.UpdatedAt,
			DeployedAt:               command.DeployedAt,
		},
	})
}

func (h *CustomBotsHandler) HandleCreateCustomCommand(c *fiber.Ctx, req wire.CustomCommandCreateRequestWire) error {
	session := c.Locals("session").(*session.Session)
	req.Normalize()

	guildID, err := handlers.QueryID(c, "guild_id")
	if err != nil {
		return err
	}

	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityCustomBot); err != nil {
		return err
	}

	features, err := h.planStore.GetPlanFeaturesForGuild(c.UserContext(), guildID)
	if err != nil {
		return err
	}

	if !features.CustomBot {
		return handlers.Forbidden("insufficient_plan", "This feature is not available on your plan!")
	}

	actionSet := actions.ActionSet{}
	err = json.Unmarshal(req.Actions, &actionSet)
	if err != nil {
		return err
	}

	if err := handlers.CheckActionSetLimit(actionSet, features); err != nil {
		return err
	}
	if err := handlers.CheckUserTargets(actionSet, commandUserInputs(req.Parameters, req.DefaultMemberPermissions.Valid)); err != nil {
		return err
	}

	existingCount, err := h.customCommandStore.CountCustomCommands(c.UserContext(), guildID)
	if err != nil {
		return err
	}

	if int(existingCount) >= features.MaxCustomCommands {
		return handlers.Forbidden("insufficient_plan", "You have reached the maximum number of custom commands for your plan!")
	}

	derivedPerms, err := h.derivePermissionsForUser(c, session, guildID)
	if err != nil {
		return err
	}

	rawParameters, err := json.Marshal(req.Parameters)
	if err != nil {
		return err
	}

	// Validate has checked them already.
	permissions, _ := wire.ParseCommandPermissions(req.DefaultMemberPermissions)

	command, err := h.customCommandStore.CreateCustomCommand(c.UserContext(), model.CustomCommand{
		ID:                       common.InternalID(),
		GuildID:                  guildID,
		Name:                     req.Name,
		Description:              req.Description,
		Parameters:               rawParameters,
		Actions:                  actionSet,
		DerivedPermissions:       &derivedPerms,
		DefaultMemberPermissions: permissions,
		CreatedAt:                time.Now().UTC(),
		UpdatedAt:                time.Now().UTC(),
	})
	if err != nil {
		return err
	}
	h.auditLog.Log(c.UserContext(), audit.ChangeEntry(guildID, session.UserID, model.AuditLogEntityCustomCommand, model.AuditLogActionCreated, command.ID, model.AuditLogData{Name: command.Name}))

	return c.JSON(wire.CustomCommandCreateResponseWire{
		Success: true,
		Data: wire.CustomCommandWire{
			ID:                       command.ID,
			Name:                     command.Name,
			Description:              command.Description,
			Enabled:                  command.Enabled,
			Parameters:               req.Parameters,
			Actions:                  command.Actions,
			DefaultMemberPermissions: wire.CommandPermissionsWire(command.DefaultMemberPermissions),
			CreatedAt:                command.CreatedAt,
			UpdatedAt:                command.UpdatedAt,
			DeployedAt:               command.DeployedAt,
		},
	})
}

func (h *CustomBotsHandler) HandleUpdateCustomCommand(c *fiber.Ctx, req wire.CustomCommandUpdateRequestWire) error {
	session := c.Locals("session").(*session.Session)
	req.Normalize()

	guildID, err := handlers.QueryID(c, "guild_id")
	if err != nil {
		return err
	}

	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityCustomBot); err != nil {
		return err
	}

	features, err := h.planStore.GetPlanFeaturesForGuild(c.UserContext(), guildID)
	if err != nil {
		return err
	}

	if !features.CustomBot {
		return handlers.Forbidden("insufficient_plan", "This feature is not available on your plan!")
	}

	actionSet := actions.ActionSet{}
	err = json.Unmarshal(req.Actions, &actionSet)
	if err != nil {
		return err
	}

	if err := handlers.CheckActionSetLimit(actionSet, features); err != nil {
		return err
	}
	if err := handlers.CheckUserTargets(actionSet, commandUserInputs(req.Parameters, req.DefaultMemberPermissions.Valid)); err != nil {
		return err
	}

	derivedPerms, err := h.derivePermissionsForUser(c, session, guildID)
	if err != nil {
		return err
	}

	rawParameters, err := json.Marshal(req.Parameters)
	if err != nil {
		return fmt.Errorf("Failed to marshal parameters: %w", err)
	}

	// Validate has checked them already.
	permissions, _ := wire.ParseCommandPermissions(req.DefaultMemberPermissions)

	command, err := h.customCommandStore.UpdateCustomCommand(c.UserContext(), model.CustomCommand{
		ID:                       c.Params("commandID"),
		GuildID:                  guildID,
		Name:                     req.Name,
		Description:              req.Description,
		Enabled:                  req.Enabled,
		Parameters:               rawParameters,
		Actions:                  actionSet,
		DerivedPermissions:       &derivedPerms,
		DefaultMemberPermissions: permissions,
		UpdatedAt:                time.Now().UTC(),
	})
	if err != nil {
		return err
	}
	h.auditLog.Log(c.UserContext(), audit.ChangeEntry(guildID, session.UserID, model.AuditLogEntityCustomCommand, model.AuditLogActionUpdated, command.ID, model.AuditLogData{Name: command.Name}))

	return c.JSON(wire.CustomCommandCreateResponseWire{
		Success: true,
		Data: wire.CustomCommandWire{
			ID:                       command.ID,
			Name:                     command.Name,
			Description:              command.Description,
			Enabled:                  command.Enabled,
			Parameters:               req.Parameters,
			Actions:                  command.Actions,
			DefaultMemberPermissions: wire.CommandPermissionsWire(command.DefaultMemberPermissions),
			CreatedAt:                command.CreatedAt,
			UpdatedAt:                command.UpdatedAt,
		},
	})
}

func (h *CustomBotsHandler) HandleDeleteCustomCommand(c *fiber.Ctx) error {
	guildID, err := handlers.QueryID(c, "guild_id")
	if err != nil {
		return err
	}

	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityCustomBot); err != nil {
		return err
	}

	command, err := h.customCommandStore.DeleteCustomCommand(c.UserContext(), guildID, c.Params("commandID"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return handlers.NotFound("command_not_found", "No command found with this ID")
		}
		return err
	}
	h.auditLog.Log(c.UserContext(), audit.ChangeEntry(guildID, sessionUserID(c), model.AuditLogEntityCustomCommand, model.AuditLogActionDeleted, command.ID, model.AuditLogData{Name: command.Name}))

	return c.JSON(wire.CustomCommandDeleteResponseWire{
		Success: true,
	})
}

func (h *CustomBotsHandler) HandleDeployCustomCommands(c *fiber.Ctx) error {
	guildID, err := handlers.QueryID(c, "guild_id")
	if err != nil {
		return err
	}

	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityCustomBot); err != nil {
		return err
	}

	features, err := h.planStore.GetPlanFeaturesForGuild(c.UserContext(), guildID)
	if err != nil {
		return err
	}

	if !features.CustomBot {
		return handlers.Forbidden("insufficient_plan", "This feature is not available on your plan!")
	}

	customBot, err := h.customBotManager.GetCustomBotByGuildID(c.UserContext(), guildID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return handlers.NotFound("not_configured", "There is no custom bot configured right now, you need to configure one first.")
		}
		return fmt.Errorf("Failed to retrieve custom bot: %w", err)
	}

	commands, err := h.customCommandStore.GetCustomCommands(c.UserContext(), guildID)
	if err != nil {
		return fmt.Errorf("Failed to retrieve custom commands: %w", err)
	}

	err, payload := commandsToPayload(commands)
	var collision *NameCollisionError
	var conflict *PermissionConflictError
	switch {
	case errors.As(err, &collision):
		return &wire.Error{
			Code:    "name_collision",
			Message: "There are name collisions in your custom commands, please fix them first.",
			Data:    collision,
		}
	case errors.As(err, &conflict):
		top := strings.SplitN(conflict.FirstName, " ", 2)[0]
		return &wire.Error{
			Code:    "permission_conflict",
			Message: fmt.Sprintf("/%s and /%s need the same setting for who can use them, as Discord only has one for all commands under /%s.", conflict.FirstName, conflict.SecondName, top),
			Data:    conflict,
		}
	case err != nil:
		return err
	}

	invalidToken := handlers.BadRequest("invalid_token", "Discord no longer accepts your custom bot's token. Set up the custom bot again in Server Settings, under Bot Profile.")
	if !customBot.TokenUsable() {
		return invalidToken
	}

	// Sent through disgo so Discord's reason for rejecting the commands reaches the user, rather
	// than an internal server error.
	err = rest.ClientForToken(customBot.Token).Do(disrest.SetGuildCommands.Compile(nil, customBot.ApplicationID, guildID), payload, nil)
	if err != nil {
		switch {
		case common.IsDiscordRestStatusCode(err, 401):
			return invalidToken
		case common.IsDiscordRestErrorCode(err, disrest.JSONErrorCodeMissingAccess):
			return handlers.BadRequest("missing_access", "Your custom bot can't add commands to this server. Invite it to the server again from Server Settings, under Bot Profile.")
		}
		return fmt.Errorf("Failed to deploy commands: %w", err)
	}

	_, err = h.customCommandStore.SetCustomCommandsDeployedAt(c.UserContext(), guildID, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("Failed to set deployed_at: %w", err)
	}
	h.auditLog.Log(c.UserContext(), audit.ChangeEntry(guildID, sessionUserID(c), model.AuditLogEntityCustomCommand, model.AuditLogActionDeployed, "", model.AuditLogData{Count: len(commands)}))

	return c.JSON(wire.CustomCommandsDeployResponseWire{
		Success: true,
	})
}

// commandsToPayload converts a list of custom commands to a list of Discord application commands
// This still uses discordgo because I didn't have the nerve to convert it to disgo yet.
func commandsToPayload(commands []model.CustomCommand) (error, []*discordgo.ApplicationCommand) {
	res := make([]*discordgo.ApplicationCommand, 0, len(commands))
	// Discord only takes permissions on the top-level command, so every command under it has to
	// agree on them. rootFirst is the first command seen under each top-level name.
	rootFirst := make(map[string]model.CustomCommand)

	for _, cmd := range commands {
		nameParts := strings.Split(cmd.Name, " ")

		parameters := make([]wire.CustomCommandParameterWire, 0, len(cmd.Parameters))
		err := json.Unmarshal(cmd.Parameters, &parameters)
		if err != nil {
			return fmt.Errorf("Failed to unmarshal command parameters: %w", err), nil
		}

		options := make([]*discordgo.ApplicationCommandOption, 0, len(cmd.Parameters))
		for _, param := range parameters {
			options = append(options, &discordgo.ApplicationCommandOption{
				Type:        discordgo.ApplicationCommandOptionType(param.Type),
				Name:        param.Name,
				Description: param.Description,
				Required:    true,
			})
		}

		var rootCMD *discordgo.ApplicationCommand
		for _, c := range res {
			if c.Name == nameParts[0] {
				// A top-level command can't have subcommands as well, whichever comes first.
				if len(nameParts) == 1 || !strings.Contains(rootFirst[nameParts[0]].Name, " ") {
					return &NameCollisionError{
						FirstName:  cmd.Name,
						SecondName: c.Name,
					}, nil
				} else {
					rootCMD = c
					break
				}
			}
		}

		if rootCMD == nil {
			rootCMD = &discordgo.ApplicationCommand{
				Type:        discordgo.ChatApplicationCommand,
				Name:        nameParts[0],
				Description: cmd.Description,
			}
			if len(nameParts) == 1 {
				rootCMD.Options = options
			}
			if cmd.DefaultMemberPermissions.Valid {
				perms := cmd.DefaultMemberPermissions.Int64
				rootCMD.DefaultMemberPermissions = &perms
			}
			res = append(res, rootCMD)
			rootFirst[nameParts[0]] = cmd
		} else if first := rootFirst[nameParts[0]]; first.DefaultMemberPermissions != cmd.DefaultMemberPermissions {
			return &PermissionConflictError{
				FirstName:  first.Name,
				SecondName: cmd.Name,
			}, nil
		}

		var secondCMD *discordgo.ApplicationCommandOption
		if len(nameParts) >= 2 {
			for _, c := range rootCMD.Options {
				if c.Name == nameParts[1] {
					if len(nameParts) == 2 || c.Type != discordgo.ApplicationCommandOptionSubCommandGroup {
						return &NameCollisionError{
							FirstName:  cmd.Name,
							SecondName: c.Name,
						}, nil
					} else {
						secondCMD = c
						break
					}
				}
			}

			if secondCMD == nil {
				secondCMD = &discordgo.ApplicationCommandOption{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        nameParts[1],
					Description: cmd.Description,
				}
				if len(nameParts) == 2 {
					secondCMD.Options = options
				}
				rootCMD.Options = append(rootCMD.Options, secondCMD)
			}
		}

		if len(nameParts) >= 3 {
			for _, c := range secondCMD.Options {
				if c.Name == nameParts[2] {
					return &NameCollisionError{
						FirstName:  cmd.Name,
						SecondName: c.Name,
					}, nil
				}
			}

			secondCMD.Type = discordgo.ApplicationCommandOptionSubCommandGroup
			secondCMD.Options = append(secondCMD.Options, &discordgo.ApplicationCommandOption{
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Name:        nameParts[2],
				Description: cmd.Description,
				Options:     options,
			})
		}
	}

	return nil, res
}

type NameCollisionError struct {
	FirstName  string `json:"first_name"`
	SecondName string `json:"second_name"`
}

func (e *NameCollisionError) Error() string {
	return fmt.Sprintf("Name collision between %s and %s", e.FirstName, e.SecondName)
}

// PermissionConflictError is returned when two commands under the same top-level name have
// different permissions, which Discord can't tell apart.
type PermissionConflictError struct {
	FirstName  string `json:"first_name"`
	SecondName string `json:"second_name"`
}

func (e *PermissionConflictError) Error() string {
	return fmt.Sprintf("Permission conflict between %s and %s", e.FirstName, e.SecondName)
}

// commandUserInputs is what the actions of a command with the parameters can take members from.
// A restricted command has Who can use it permissions.
func commandUserInputs(parameters []wire.CustomCommandParameterWire, restricted bool) actions.UserInputs {
	in := actions.UserInputs{Restricted: restricted}
	for _, p := range parameters {
		if p.Type == int(discord.ApplicationCommandOptionTypeUser) || p.Type == int(discord.ApplicationCommandOptionTypeMentionable) {
			in.Options = append(in.Options, p.Name)
		}
	}
	return in
}

// derivePermissionsForUser records the authority the requesting user has over the command's actions,
// resolving their member with their own OAuth token.
func (h *CustomBotsHandler) derivePermissionsForUser(c *fiber.Ctx, session *session.Session, guildID common.ID) (actions.ActionDerivedPermissions, error) {
	member, err := h.am.GetMemberForUser(c.UserContext(), session, guildID)
	if err != nil {
		return actions.ActionDerivedPermissions{}, fmt.Errorf("Failed to get member: %w", err)
	}

	derivedPerms, err := h.actionParser.DerivePermissionsForActions(c.UserContext(), *member, guildID, 0)
	if err != nil {
		return actions.ActionDerivedPermissions{}, handlers.BadRequest("invalid_actions", err.Error())
	}

	return derivedPerms, nil
}
