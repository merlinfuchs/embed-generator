-- Billing state of plans bought outside Discord. Access itself still comes from entitlements,
-- which get one row per subscription or purchase linked through subscription_id or purchase_id.
CREATE TABLE IF NOT EXISTS subscriptions (
  id TEXT PRIMARY KEY,
  type TEXT NOT NULL,
  user_id TEXT NOT NULL,
  guild_id TEXT NOT NULL,
  customer_id TEXT NOT NULL,
  price_id TEXT NOT NULL,
  status TEXT NOT NULL,
  current_period_ends_at TIMESTAMP,
  canceled_at TIMESTAMP,
  -- When the provider produced the state stored here, so an older event arriving late is dropped.
  event_occurred_at TIMESTAMP NOT NULL,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS subscriptions_user_id ON subscriptions (user_id);

CREATE TABLE IF NOT EXISTS purchases (
  id TEXT PRIMARY KEY,
  type TEXT NOT NULL,
  user_id TEXT NOT NULL,
  -- NULL for purchases that belong to the user instead of a server.
  guild_id TEXT,
  customer_id TEXT NOT NULL,
  price_id TEXT NOT NULL,
  refunded_at TIMESTAMP,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS purchases_user_id ON purchases (user_id);

ALTER TABLE entitlements ADD COLUMN IF NOT EXISTS subscription_id TEXT REFERENCES subscriptions (id);
ALTER TABLE entitlements ADD COLUMN IF NOT EXISTS purchase_id TEXT REFERENCES purchases (id);

CREATE UNIQUE INDEX IF NOT EXISTS entitlements_subscription_id ON entitlements (subscription_id);
CREATE UNIQUE INDEX IF NOT EXISTS entitlements_purchase_id ON entitlements (purchase_id);
