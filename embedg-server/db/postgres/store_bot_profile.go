package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/db/postgres/pgmodel"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"gopkg.in/guregu/null.v4"
)

var _ store.BotProfileStore = (*Client)(nil)

func (c *Client) UpsertBotProfile(ctx context.Context, profile model.BotProfile) (*model.BotProfile, error) {
	row, err := c.Q.UpsertBotProfile(ctx, pgmodel.UpsertBotProfileParams{
		GuildID:    profile.GuildID.String(),
		Nick:       pgtype.Text{String: profile.Nick.String, Valid: profile.Nick.Valid},
		AvatarHash: pgtype.Text{String: profile.AvatarHash.String, Valid: profile.AvatarHash.Valid},
		BannerHash: pgtype.Text{String: profile.BannerHash.String, Valid: profile.BannerHash.Valid},
		Bio:        pgtype.Text{String: profile.Bio.String, Valid: profile.Bio.Valid},
		UpdatedBy:  profile.UpdatedBy.String(),
		UpdatedAt:  pgtype.Timestamp{Time: profile.UpdatedAt, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	return rowToBotProfile(row), nil
}

func (c *Client) GetBotProfile(ctx context.Context, guildID common.ID) (*model.BotProfile, error) {
	row, err := c.Q.GetBotProfile(ctx, guildID.String())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	return rowToBotProfile(row), nil
}

func (c *Client) GetBotProfiles(ctx context.Context) ([]model.BotProfile, error) {
	rows, err := c.Q.GetBotProfiles(ctx)
	if err != nil {
		return nil, err
	}
	profiles := make([]model.BotProfile, len(rows))
	for i, row := range rows {
		profiles[i] = *rowToBotProfile(row)
	}
	return profiles, nil
}

func (c *Client) DeleteBotProfile(ctx context.Context, guildID common.ID) error {
	return c.Q.DeleteBotProfile(ctx, guildID.String())
}

func (c *Client) SetBotProfilePlanLapsedAt(ctx context.Context, guildID common.ID, lapsedAt null.Time) error {
	return c.Q.SetBotProfilePlanLapsedAt(ctx, pgmodel.SetBotProfilePlanLapsedAtParams{
		GuildID:      guildID.String(),
		PlanLapsedAt: pgtype.Timestamp{Time: lapsedAt.Time, Valid: lapsedAt.Valid},
	})
}

func rowToBotProfile(row pgmodel.BotProfile) *model.BotProfile {
	return &model.BotProfile{
		GuildID:      common.DefinitelyID(row.GuildID),
		Nick:         null.NewString(row.Nick.String, row.Nick.Valid),
		AvatarHash:   null.NewString(row.AvatarHash.String, row.AvatarHash.Valid),
		BannerHash:   null.NewString(row.BannerHash.String, row.BannerHash.Valid),
		Bio:          null.NewString(row.Bio.String, row.Bio.Valid),
		UpdatedBy:    common.DefinitelyID(row.UpdatedBy),
		UpdatedAt:    row.UpdatedAt.Time,
		PlanLapsedAt: null.NewTime(row.PlanLapsedAt.Time, row.PlanLapsedAt.Valid),
	}
}
