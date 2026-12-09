package bot_profile

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/disgoorg/disgo/discord"
	disrest "github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/omit"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"gopkg.in/guregu/null.v4"
)

const (
	sweepInterval = 15 * time.Minute
	// disgo waits out every 429 it gets, and Discord doesn't say how often a profile can change.
	requestTimeout = 15 * time.Second
)

// ErrRateLimited is returned when Discord didn't take the change in time, most likely because the
// profile was changed too often.
var ErrRateLimited = errors.New("bot profile change rate limited")

// BotProfileManager changes the main bot's profile in a server and clears it when the server's plan
// no longer includes it.
type BotProfileManager struct {
	store     store.BotProfileStore
	planStore store.PlanStore
	rest      disrest.Rest
	shards    common.Shards
}

func NewBotProfileManager(
	botProfileStore store.BotProfileStore,
	planStore store.PlanStore,
	rest disrest.Rest,
	shards common.Shards,
) *BotProfileManager {
	return &BotProfileManager{
		store:     botProfileStore,
		planStore: planStore,
		rest:      rest,
		shards:    shards,
	}
}

func (m *BotProfileManager) Run(ctx context.Context) {
	ticker := time.NewTicker(sweepInterval)
	defer ticker.Stop()

	// Also right away, or frequent deploys would keep pushing the first sweep back.
	for {
		if err := m.sweep(ctx); err != nil {
			slog.Error("Failed to check bot profiles against plans", slog.Any("error", err))
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// ProfileUpdate replaces the whole profile. An empty Nick or Bio removes it. Avatar and Banner keep
// the current image when omitted, remove it when nil and replace it otherwise.
type ProfileUpdate struct {
	Nick   string
	Bio    string
	Avatar omit.Omit[*discord.Icon]
	Banner omit.Omit[*discord.Icon]
}

// GetBotProfile returns the guild's profile, or nil if the bot uses its own there.
func (m *BotProfileManager) GetBotProfile(ctx context.Context, guildID common.ID) (*model.BotProfile, error) {
	profile, err := m.store.GetBotProfile(ctx, guildID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	return profile, err
}

// Update changes the profile on Discord and stores what Discord made of it. It returns nil when
// nothing is left that differs from the bot's own profile.
func (m *BotProfileManager) Update(ctx context.Context, guildID common.ID, userID common.ID, update ProfileUpdate) (*model.BotProfile, error) {
	member, err := m.updateCurrentMember(ctx, guildID, discord.CurrentMemberUpdate{
		Nick:   &update.Nick,
		Bio:    &update.Bio,
		Avatar: update.Avatar,
		Banner: update.Banner,
	})
	if err != nil {
		return nil, err
	}

	profile := model.BotProfile{
		GuildID:    guildID,
		Nick:       null.StringFromPtr(member.Nick),
		AvatarHash: null.StringFromPtr(member.Avatar),
		BannerHash: null.StringFromPtr(member.Banner),
		Bio:        null.NewString(update.Bio, update.Bio != ""),
		UpdatedBy:  userID,
		UpdatedAt:  time.Now().UTC(),
	}
	if profileEmpty(profile) {
		return nil, m.store.DeleteBotProfile(ctx, guildID)
	}
	return m.store.UpsertBotProfile(ctx, profile)
}

// Reset puts the bot's own profile back in the guild.
func (m *BotProfileManager) Reset(ctx context.Context, guildID common.ID) error {
	empty := ""
	update := discord.CurrentMemberUpdate{
		Nick:   &empty,
		Bio:    &empty,
		Avatar: omit.NewNilPtr[discord.Icon](),
		Banner: omit.NewNilPtr[discord.Icon](),
	}
	_, err := m.updateCurrentMember(ctx, guildID, update)
	if common.IsDiscordRestErrorCode(err, disrest.JSONErrorCodeLackPermissionsToPerformAction) {
		// Only the nick needs Change Nickname. The rest still goes, and the server's admins can
		// change the nick themselves.
		update.Nick = nil
		_, err = m.updateCurrentMember(ctx, guildID, update)
	}
	// The bot left the server, which takes the profile with it.
	if err != nil && !common.IsDiscordRestErrorCode(err, disrest.JSONErrorCodeUnknownGuild, disrest.JSONErrorCodeMissingAccess) {
		return err
	}

	return m.store.DeleteBotProfile(ctx, guildID)
}

// sweep resets the profiles of the guilds on this instance's shards whose plan hasn't included one
// for model.PlanGracePeriod. A failed plan lookup keeps the profile rather than taking it from a
// paying server.
func (m *BotProfileManager) sweep(ctx context.Context) error {
	profiles, err := m.store.GetBotProfiles(ctx)
	if err != nil {
		return fmt.Errorf("failed to get bot profiles: %w", err)
	}

	for _, profile := range profiles {
		if !m.shards.Owns(profile.GuildID) {
			continue
		}

		features, err := m.planStore.GetPlanFeaturesForGuild(ctx, profile.GuildID)
		if err != nil {
			slog.Error("Failed to get plan features for bot profile", slog.Any("error", err), slog.String("guild_id", profile.GuildID.String()))
			continue
		}
		lapsedAt := null.Time{}
		if !features.BotProfile {
			lapsedAt = profile.PlanLapsedAt
			if !lapsedAt.Valid {
				lapsedAt = null.TimeFrom(time.Now().UTC())
			}
		}
		if lapsedAt.Valid != profile.PlanLapsedAt.Valid {
			if err := m.store.SetBotProfilePlanLapsedAt(ctx, profile.GuildID, lapsedAt); err != nil {
				slog.Error("Failed to update bot profile plan state", slog.Any("error", err), slog.String("guild_id", profile.GuildID.String()))
			}
			continue
		}
		if !lapsedAt.Valid || time.Since(lapsedAt.Time) < model.PlanGracePeriod {
			continue
		}

		if err := m.Reset(ctx, profile.GuildID); err != nil {
			slog.Error("Failed to reset bot profile", slog.Any("error", err), slog.String("guild_id", profile.GuildID.String()))
		}
	}

	return nil
}

// updateCurrentMember gives up after requestTimeout instead of waiting out Discord's rate limit.
func (m *BotProfileManager) updateCurrentMember(ctx context.Context, guildID common.ID, update discord.CurrentMemberUpdate) (*discord.Member, error) {
	reqCtx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	member, err := m.rest.UpdateCurrentMember(guildID, update, disrest.WithCtx(reqCtx))
	if err != nil && ctx.Err() == nil && errors.Is(reqCtx.Err(), context.DeadlineExceeded) {
		return nil, ErrRateLimited
	}
	return member, err
}

func profileEmpty(p model.BotProfile) bool {
	return !p.Nick.Valid && !p.AvatarHash.Valid && !p.BannerHash.Valid && !p.Bio.Valid
}
