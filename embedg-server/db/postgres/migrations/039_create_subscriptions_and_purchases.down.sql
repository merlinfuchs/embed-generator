DROP INDEX IF EXISTS entitlements_purchase_id;
DROP INDEX IF EXISTS entitlements_subscription_id;
ALTER TABLE entitlements DROP COLUMN IF EXISTS purchase_id;
ALTER TABLE entitlements DROP COLUMN IF EXISTS subscription_id;
DROP TABLE IF EXISTS purchases;
DROP TABLE IF EXISTS subscriptions;
