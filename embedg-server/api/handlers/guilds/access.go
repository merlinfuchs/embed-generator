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
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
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

	policy, err := h.am.Policy(c.UserContext(), guildID)
	if err != nil {
		return err
	}

	return c.JSON(wire.GetAccessPolicyResponseWire{
		Success: true,
		Data:    h.accessPolicyToWire(c.UserContext(), policy, access.UserIsAdmin),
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

	current, err := h.am.Policy(c.UserContext(), guildID)
	if err != nil {
		return err
	}
	existing := make(map[grantKey]model.AccessGrant, len(current.Grants))
	for _, grant := range current.Grants {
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
				return handlers.BadRequest("invalid_permission", "Access can only be given by the Manage Webhooks, Manage Messages, or Manage Server permission.")
			}
		case model.AccessGrantTypeRole:
			memberGrants++
			if key.TargetID == guildID {
				return handlers.BadRequest("invalid_role", "Access can't be given to @everyone.")
			}
			// A grant for a role that was deleted since can stay until someone removes it.
			if !isExisting && !slices.ContainsFunc(state.Roles, func(role discord.Role) bool { return role.ID == key.TargetID }) {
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
		default:
			return handlers.BadRequest("invalid_grant", "Access can only be given by permission, role, or member.")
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

	if memberGrants > model.MaxRoleAndUserAccessGrants {
		return handlers.BadRequest("too_many_grants", fmt.Sprintf("You can give access to up to %d roles and users.", model.MaxRoleAndUserAccessGrants))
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

	return c.JSON(wire.UpdateAccessPolicyResponseWire{
		Success: true,
		Data:    h.accessPolicyToWire(c.UserContext(), policy, true),
	})
}

func (h *GuildsHanlder) accessPolicyToWire(ctx context.Context, policy model.AccessPolicy, canEdit bool) wire.AccessPolicyWire {
	grants := make([]wire.AccessGrantWire, len(policy.Grants))
	for i, grant := range policy.Grants {
		grants[i] = wire.AccessGrantWire{
			Type:      string(grant.Type),
			TargetID:  grant.TargetID,
			CreatedBy: common.NullID{ID: grant.CreatedBy, Valid: grant.CreatedBy != 0},
			CreatedAt: null.NewTime(grant.CreatedAt, !grant.CreatedAt.IsZero()),
		}

		if grant.Type == model.AccessGrantTypeUser {
			member, err := h.am.GetGuildMember(ctx, policy.GuildID, grant.TargetID)
			if err != nil {
				if !common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownMember, rest.JSONErrorCodeUnknownUser) {
					slog.Error("Failed to get member for access grant", slog.Any("error", err))
				}
				continue
			}
			grants[i].UserName = null.StringFrom(member.EffectiveName())
			grants[i].UserAvatar = null.StringFrom(member.EffectiveAvatarURL())
		}
	}

	return wire.AccessPolicyWire{
		Customized: policy.Customized,
		Grants:     grants,
		UpdatedBy:  common.NullID{ID: policy.UpdatedBy, Valid: policy.Customized},
		UpdatedAt:  null.NewTime(policy.UpdatedAt, policy.Customized),
		CanEdit:    canEdit,
	}
}
