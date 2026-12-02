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
)

var _ store.AccessPolicyStore = (*Client)(nil)

func (c *Client) GetAccessPolicy(ctx context.Context, guildID common.ID) (model.AccessPolicy, error) {
	row, err := c.Q.GetGuildAccessPolicy(ctx, int64(guildID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.AccessPolicy{
				GuildID: guildID,
				Grants:  model.DefaultAccessGrants(),
			}, nil
		}
		return model.AccessPolicy{}, err
	}

	rows, err := c.Q.GetGuildAccessGrants(ctx, int64(guildID))
	if err != nil {
		return model.AccessPolicy{}, err
	}

	grants := make([]model.AccessGrant, len(rows))
	for i, row := range rows {
		grants[i] = model.AccessGrant{
			Type:         model.AccessGrantType(row.Type),
			TargetID:     common.ID(row.TargetID),
			Capabilities: model.Capabilities(row.Capabilities),
			CreatedBy:    common.ID(row.CreatedBy),
			CreatedAt:    row.CreatedAt.Time,
		}
	}

	return model.AccessPolicy{
		GuildID:    guildID,
		Customized: true,
		Grants:     grants,
		UpdatedBy:  common.ID(row.UpdatedBy),
		UpdatedAt:  row.UpdatedAt.Time,
	}, nil
}

func (c *Client) SetAccessPolicy(ctx context.Context, policy model.AccessPolicy) error {
	tx, err := c.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := c.Q.WithTx(tx)

	err = q.UpsertGuildAccessPolicy(ctx, pgmodel.UpsertGuildAccessPolicyParams{
		GuildID:   int64(policy.GuildID),
		UpdatedBy: int64(policy.UpdatedBy),
		UpdatedAt: pgtype.Timestamp{Time: policy.UpdatedAt, Valid: true},
	})
	if err != nil {
		return err
	}

	if err := q.DeleteGuildAccessGrants(ctx, int64(policy.GuildID)); err != nil {
		return err
	}

	for _, grant := range policy.Grants {
		err := q.InsertGuildAccessGrant(ctx, pgmodel.InsertGuildAccessGrantParams{
			GuildID:      int64(policy.GuildID),
			Type:         string(grant.Type),
			TargetID:     int64(grant.TargetID),
			Capabilities: int64(grant.Capabilities),
			CreatedBy:    int64(grant.CreatedBy),
			CreatedAt:    pgtype.Timestamp{Time: grant.CreatedAt, Valid: true},
		})
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}
