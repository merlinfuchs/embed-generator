package access

import (
	"context"
	"slices"
	"strconv"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

// Policy returns the guild's access policy. Instances cache it on their own and never tell each
// other about changes, so a change takes up to the cache TTL to reach the other instances.
func (m *AccessManager) Policy(ctx context.Context, guildID common.ID) (model.AccessPolicy, error) {
	key := strconv.FormatUint(uint64(guildID), 10)
	policy, err := common.GetOrSet(&m.singleFlight, "policy:"+key, m.policyCache, func() (*model.AccessPolicy, error) {
		policy, err := m.policyStore.GetAccessPolicy(ctx, guildID)
		if err != nil {
			return nil, err
		}
		return &policy, nil
	})
	if err != nil {
		return model.AccessPolicy{}, err
	}
	return *policy, nil
}

// SetPolicy saves the policy and drops this instance's cached copy.
func (m *AccessManager) SetPolicy(ctx context.Context, policy model.AccessPolicy) error {
	if err := m.policyStore.SetAccessPolicy(ctx, policy); err != nil {
		return err
	}
	m.policyCache.Delete("policy:" + strconv.FormatUint(uint64(policy.GuildID), 10))
	return nil
}

// grantPermissions ORs the permissions of the policy's permission grants, which is all a guild
// level check has to look for in the member's channel permissions.
func grantPermissions(grants []model.AccessGrant) discord.Permissions {
	var res discord.Permissions
	for _, grant := range grants {
		if grant.Type == model.AccessGrantTypePermission {
			res |= discord.Permissions(grant.TargetID)
		}
	}
	return res
}

// capabilities is what the grants give the member. permissions are the member's permissions where
// access is checked: in one channel, or ORed over the guild's channels for guild level access.
//
// Role and user grants also need View Channel and sendPermission in the channel, so they can't be
// used to post in a channel the member couldn't post in on Discord. Permission grants don't: Manage
// Webhooks alone has always been enough. At guild level sendPermission is 0 and role and user
// grants only need to match.
func capabilities(grants []model.AccessGrant, member discord.Member, permissions discord.Permissions, sendPermission discord.Permissions) model.Capabilities {
	// Owners get every permission from memberPermissions, so this covers them too.
	if permissions.Has(discord.PermissionAdministrator) {
		return model.CapabilitiesAll
	}
	if isTimedOut(member) {
		return 0
	}

	canSend := sendPermission == 0 || permissions.Has(discord.PermissionViewChannel|sendPermission)

	var res model.Capabilities
	for _, grant := range grants {
		switch grant.Type {
		case model.AccessGrantTypePermission:
			if permissions.Has(discord.Permissions(grant.TargetID)) {
				res |= grant.Capabilities
			}
		case model.AccessGrantTypeRole:
			if canSend && slices.Contains(member.RoleIDs, grant.TargetID) {
				res |= grant.Capabilities
			}
		case model.AccessGrantTypeUser:
			if canSend && member.User.ID == grant.TargetID {
				res |= grant.Capabilities
			}
		}
	}
	return res
}

// sendPermissionFor is the permission posting in the channel takes. A thread's permissions are its
// parent's, where posting in threads is its own permission.
func sendPermissionFor(channel discord.Channel) discord.Permissions {
	if _, ok := channel.(discord.GuildThread); ok {
		return discord.PermissionSendMessagesInThreads
	}
	return discord.PermissionSendMessages
}

// CapabilitiesForInteraction is what the member who ran a command or clicked a component may do
// in the channel it happened in. Discord already resolved their permissions for that channel.
func (m *AccessManager) CapabilitiesForInteraction(ctx context.Context, guildID common.ID, channel discord.Channel, member discord.ResolvedMember) (model.Capabilities, error) {
	policy, err := m.Policy(ctx, guildID)
	if err != nil {
		return 0, err
	}
	return capabilities(policy.Grants, member.Member, member.Permissions, sendPermissionFor(channel)), nil
}
