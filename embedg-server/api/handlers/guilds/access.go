package guilds

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/audit"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"golang.org/x/sync/errgroup"
	"gopkg.in/guregu/null.v4"
)

// HandleGetAccessPolicy shows the server's access settings to anyone with access, so staff can see
// who else has it. Only the owner and administrators can change them.
func (h *GuildsHanlder) HandleGetAccessPolicy(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)
	guildID, err := handlers.ParamID(c, "guildID")
	if err != nil {
		return err
	}

	access, err := h.am.GetGuildAccessForSession(c.UserContext(), session, guildID)
	if err != nil {
		return err
	}
	if err := access.Denied(model.CapabilityAny); err != nil {
		return err
	}

	return c.JSON(wire.GetAccessPolicyResponseWire{
		Success: true,
		Data:    h.accessPolicyToWire(c.UserContext(), access.Policy, access.UserIsAdmin),
	})
}

type grantKey struct {
	Type     model.AccessGrantType
	TargetID common.ID
}

func (h *GuildsHanlder) HandleUpdateAccessPolicy(c *fiber.Ctx, req wire.UpdateAccessPolicyRequestWire) error {
	session := c.Locals("session").(*session.Session)
	guildID, err := handlers.ParamID(c, "guildID")
	if err != nil {
		return err
	}

	// Checked against the user's own Discord permissions, never their grants, so a grant can't be
	// used to hand out more access.
	access, err := h.am.GetGuildAccessForSession(c.UserContext(), session, guildID)
	if err != nil {
		return err
	}
	if err := access.Denied(model.CapabilityAny); err != nil {
		return err
	}
	if !access.UserIsAdmin {
		return handlers.Forbidden("missing_access", "Only the server owner and administrators can change who has access.")
	}

	existing := make(map[grantKey]model.AccessGrant, len(access.Policy.Grants))
	for _, grant := range access.Policy.Grants {
		existing[grantKey{grant.Type, grant.TargetID}] = grant
	}

	state, err := h.guildState.Guild(c.UserContext(), guildID)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	grants := make([]model.AccessGrant, 0, len(req.Grants))
	seen := make(map[grantKey]bool, len(req.Grants))
	memberGrants := 0
	permissionGrants := 0

	for _, r := range req.Grants {
		key := grantKey{model.AccessGrantType(r.Type), r.TargetID}
		if seen[key] {
			return handlers.BadRequest("duplicate_grant", "Each permission, role, and user can only be added once.")
		}
		seen[key] = true

		old, isExisting := existing[key]

		switch key.Type {
		case model.AccessGrantTypePermission:
			permissionGrants++
			if permissionGrants > 1 {
				return handlers.BadRequest("too_many_permissions", "Only one permission can give access.")
			}
			if !slices.Contains(model.GrantablePermissions, discord.Permissions(key.TargetID)) {
				return handlers.BadRequest("invalid_permission", "Access can only be given by the Manage Webhooks, Manage Messages, Manage Server, or Administrator permission.")
			}
		case model.AccessGrantTypeRole:
			memberGrants++
			if key.TargetID == guildID {
				return handlers.BadRequest("invalid_role", "Access can't be given to @everyone.")
			}
			// A grant for a role that was deleted since can stay until someone removes it.
			if _, ok := state.Role(key.TargetID); !isExisting && !ok {
				return handlers.BadRequest("unknown_role", "One of the roles doesn't exist anymore.")
			}
		case model.AccessGrantTypeUser:
			memberGrants++
			if !isExisting {
				if _, err := h.am.GetGuildMember(c.UserContext(), guildID, key.TargetID); err != nil {
					if common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownMember, rest.JSONErrorCodeUnknownUser) {
						return handlers.BadRequest("unknown_member", "One of the users isn't a member of this server.")
					}
					return err
				}
			}
		}

		grant := model.AccessGrant{
			Type:         key.Type,
			TargetID:     key.TargetID,
			Capabilities: model.CapabilitiesAll,
			CreatedBy:    session.UserID,
			CreatedAt:    now,
		}
		// The default grant was never saved, so it has no creator yet.
		if isExisting && old.CreatedBy != 0 {
			grant = old
		}
		grants = append(grants, grant)
	}

	if permissionGrants == 0 {
		return handlers.BadRequest("missing_permission", "Pick which permission gives access.")
	}
	if memberGrants > wire.MaxRoleAndUserAccessGrants {
		return handlers.BadRequest("too_many_grants", fmt.Sprintf("You can give access to up to %d roles and users.", wire.MaxRoleAndUserAccessGrants))
	}

	policy := model.AccessPolicy{
		GuildID:    guildID,
		Customized: true,
		Grants:     grants,
		UpdatedBy:  session.UserID,
		UpdatedAt:  now,
	}
	if err := h.am.SetPolicy(c.UserContext(), policy); err != nil {
		return err
	}

	var data model.AuditLogData
	for _, grant := range grants {
		if _, ok := existing[grantKey{grant.Type, grant.TargetID}]; !ok {
			data.Added = append(data.Added, model.AuditLogGrant{Type: grant.Type, TargetID: grant.TargetID})
		}
	}
	for key := range existing {
		if !seen[key] {
			data.Removed = append(data.Removed, model.AuditLogGrant{Type: key.Type, TargetID: key.TargetID})
		}
	}
	// Saving the default as it is still customizes it, which is worth an entry.
	if len(data.Added) != 0 || len(data.Removed) != 0 || !access.Policy.Customized {
		h.auditLog.Log(c.UserContext(), audit.ChangeEntry(guildID, session.UserID, model.AuditLogEntityAccess, model.AuditLogActionUpdated, "", data))
	}

	return c.JSON(wire.UpdateAccessPolicyResponseWire{
		Success: true,
		Data:    h.accessPolicyToWire(c.UserContext(), policy, true),
	})
}

func (h *GuildsHanlder) accessPolicyToWire(ctx context.Context, policy model.AccessPolicy, canEdit bool) wire.AccessPolicyWire {
	grants := make([]wire.AccessGrantWire, len(policy.Grants))
	// Members who left aren't cached, so look them up at the same time instead of one by one.
	var group errgroup.Group
	for i, grant := range policy.Grants {
		grants[i] = wire.AccessGrantWire{
			Type:     string(grant.Type),
			TargetID: grant.TargetID,
		}
		if grant.Type != model.AccessGrantTypeUser {
			continue
		}

		group.Go(func() error {
			member, err := h.am.GetGuildMember(ctx, policy.GuildID, grant.TargetID)
			if err != nil {
				if !common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownMember, rest.JSONErrorCodeUnknownUser) {
					slog.Error("Failed to get member for access grant", slog.Any("error", err))
				}
				return nil
			}
			grants[i].UserName = null.StringFrom(member.EffectiveName())
			grants[i].UserAvatar = null.StringFrom(member.EffectiveAvatarURL())
			return nil
		})
	}
	_ = group.Wait()

	return wire.AccessPolicyWire{
		Grants:  grants,
		CanEdit: canEdit,
	}
}
