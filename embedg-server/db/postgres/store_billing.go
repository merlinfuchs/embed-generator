package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/db/postgres/pgmodel"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"gopkg.in/guregu/null.v4"
)

var _ store.BillingStore = (*Client)(nil)

func (c *Client) UpsertSubscription(ctx context.Context, sub model.Subscription, entitlement model.Entitlement) (bool, error) {
	tx, err := c.DB.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	q := c.Q.WithTx(tx)

	_, err = q.UpsertSubscription(ctx, pgmodel.UpsertSubscriptionParams{
		ID:                  sub.ID,
		Type:                sub.Type,
		UserID:              sub.UserID.String(),
		GuildID:             sub.GuildID.String(),
		CustomerID:          sub.CustomerID,
		PriceID:             sub.PriceID,
		Status:              sub.Status,
		CurrentPeriodEndsAt: nullTimestamp(sub.CurrentPeriodEndsAt),
		CanceledAt:          nullTimestamp(sub.CanceledAt),
		EventOccurredAt:     pgtype.Timestamp{Time: sub.EventOccurredAt, Valid: true},
		CreatedAt:           pgtype.Timestamp{Time: sub.CreatedAt, Valid: true},
		UpdatedAt:           pgtype.Timestamp{Time: sub.UpdatedAt, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	entitlement.SubscriptionID = null.StringFrom(sub.ID)
	entitlement.PurchaseID = null.String{}
	if err := upsertBillingEntitlement(ctx, q, entitlement); err != nil {
		return false, err
	}

	return true, tx.Commit(ctx)
}

func (c *Client) GetSubscription(ctx context.Context, id string) (*model.Subscription, error) {
	row, err := c.Q.GetSubscription(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	return rowToSubscription(row), nil
}

func (c *Client) GetSubscriptionsForUser(ctx context.Context, userID common.ID) ([]model.Subscription, error) {
	rows, err := c.Q.GetSubscriptionsForUser(ctx, userID.String())
	if err != nil {
		return nil, err
	}
	subs := make([]model.Subscription, len(rows))
	for i, row := range rows {
		subs[i] = *rowToSubscription(row)
	}
	return subs, nil
}

func (c *Client) InsertPurchase(ctx context.Context, purchase model.Purchase, entitlement model.Entitlement) (bool, error) {
	tx, err := c.DB.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	q := c.Q.WithTx(tx)

	_, err = q.InsertPurchase(ctx, pgmodel.InsertPurchaseParams{
		ID:         purchase.ID,
		Type:       purchase.Type,
		UserID:     purchase.UserID.String(),
		GuildID:    nullIDText(purchase.GuildID),
		CustomerID: purchase.CustomerID,
		PriceID:    purchase.PriceID,
		CreatedAt:  pgtype.Timestamp{Time: purchase.CreatedAt, Valid: true},
		UpdatedAt:  pgtype.Timestamp{Time: purchase.UpdatedAt, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	entitlement.PurchaseID = null.StringFrom(purchase.ID)
	entitlement.SubscriptionID = null.String{}
	if err := upsertBillingEntitlement(ctx, q, entitlement); err != nil {
		return false, err
	}

	return true, tx.Commit(ctx)
}

func (c *Client) GetPurchase(ctx context.Context, id string) (*model.Purchase, error) {
	row, err := c.Q.GetPurchase(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	return rowToPurchase(row), nil
}

func (c *Client) GetPurchasesForUser(ctx context.Context, userID common.ID) ([]model.Purchase, error) {
	rows, err := c.Q.GetPurchasesForUser(ctx, userID.String())
	if err != nil {
		return nil, err
	}
	purchases := make([]model.Purchase, len(rows))
	for i, row := range rows {
		purchases[i] = *rowToPurchase(row)
	}
	return purchases, nil
}

func (c *Client) RefundPurchase(ctx context.Context, id string, refundedAt time.Time) error {
	tx, err := c.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := c.Q.WithTx(tx)

	now := pgtype.Timestamp{Time: time.Now().UTC(), Valid: true}

	_, err = q.SetPurchaseRefunded(ctx, pgmodel.SetPurchaseRefundedParams{
		ID:         id,
		RefundedAt: pgtype.Timestamp{Time: refundedAt, Valid: true},
		UpdatedAt:  now,
	})
	if err != nil {
		// Already refunded, or never stored. Neither leaves anything to do.
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}

	err = q.SetPurchaseEntitlementDeleted(ctx, pgmodel.SetPurchaseEntitlementDeletedParams{
		PurchaseID: pgtype.Text{String: id, Valid: true},
		UpdatedAt:  now,
	})
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func upsertBillingEntitlement(ctx context.Context, q *pgmodel.Queries, e model.Entitlement) error {
	_, err := q.UpsertBillingEntitlement(ctx, pgmodel.UpsertBillingEntitlementParams{
		ID:              e.ID,
		UserID:          nullIDText(e.UserID),
		GuildID:         nullIDText(e.GuildID),
		UpdatedAt:       pgtype.Timestamp{Time: e.UpdatedAt, Valid: true},
		Deleted:         e.Deleted,
		SkuID:           e.SkuID,
		StartsAt:        nullTimestamp(e.StartsAt),
		EndsAt:          nullTimestamp(e.EndsAt),
		Consumed:        e.Consumed,
		ConsumedGuildID: nullIDText(e.ConsumedGuildID),
		SubscriptionID:  pgtype.Text{String: e.SubscriptionID.String, Valid: e.SubscriptionID.Valid},
		PurchaseID:      pgtype.Text{String: e.PurchaseID.String, Valid: e.PurchaseID.Valid},
	})
	return err
}

func rowToSubscription(row pgmodel.Subscription) *model.Subscription {
	return &model.Subscription{
		ID:                  row.ID,
		Type:                row.Type,
		UserID:              common.DefinitelyID(row.UserID),
		GuildID:             common.DefinitelyID(row.GuildID),
		CustomerID:          row.CustomerID,
		PriceID:             row.PriceID,
		Status:              row.Status,
		CurrentPeriodEndsAt: null.NewTime(row.CurrentPeriodEndsAt.Time, row.CurrentPeriodEndsAt.Valid),
		CanceledAt:          null.NewTime(row.CanceledAt.Time, row.CanceledAt.Valid),
		EventOccurredAt:     row.EventOccurredAt.Time,
		CreatedAt:           row.CreatedAt.Time,
		UpdatedAt:           row.UpdatedAt.Time,
	}
}

func rowToPurchase(row pgmodel.Purchase) *model.Purchase {
	var guildID common.NullID
	if row.GuildID.Valid {
		guildID = common.NullID{ID: common.DefinitelyID(row.GuildID.String), Valid: true}
	}

	return &model.Purchase{
		ID:         row.ID,
		Type:       row.Type,
		UserID:     common.DefinitelyID(row.UserID),
		GuildID:    guildID,
		CustomerID: row.CustomerID,
		PriceID:    row.PriceID,
		RefundedAt: null.NewTime(row.RefundedAt.Time, row.RefundedAt.Valid),
		CreatedAt:  row.CreatedAt.Time,
		UpdatedAt:  row.UpdatedAt.Time,
	}
}

func nullIDText(id common.NullID) pgtype.Text {
	return pgtype.Text{String: id.ID.String(), Valid: id.Valid}
}

func nullTimestamp(t null.Time) pgtype.Timestamp {
	return pgtype.Timestamp{Time: t.Time, Valid: t.Valid}
}
