-- Databases from before the current migrations can still have the subscriptions table of the old
-- Stripe checkout, and 039 kept it because of IF NOT EXISTS. It was never filled since, so it's
-- replaced with the table 039 meant to create. Databases where 039 created it are left alone.
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = current_schema() AND table_name = 'subscriptions' AND column_name = 'stripe_customer_id'
  ) THEN
    ALTER TABLE entitlements DROP CONSTRAINT IF EXISTS entitlements_subscription_id_fkey;
    DROP TABLE subscriptions;

    CREATE TABLE subscriptions (
      id TEXT PRIMARY KEY,
      type TEXT NOT NULL,
      user_id TEXT NOT NULL,
      guild_id TEXT NOT NULL,
      customer_id TEXT NOT NULL,
      price_id TEXT NOT NULL,
      status TEXT NOT NULL,
      current_period_ends_at TIMESTAMP,
      canceled_at TIMESTAMP,
      event_occurred_at TIMESTAMP NOT NULL,
      created_at TIMESTAMP NOT NULL,
      updated_at TIMESTAMP NOT NULL
    );
    CREATE INDEX subscriptions_user_id ON subscriptions (user_id);

    ALTER TABLE entitlements ADD CONSTRAINT entitlements_subscription_id_fkey
      FOREIGN KEY (subscription_id) REFERENCES subscriptions (id);
  END IF;
END
$$;
