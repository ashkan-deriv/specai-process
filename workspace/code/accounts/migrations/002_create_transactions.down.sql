-- Drop transactions table and related objects
DROP INDEX IF EXISTS idx_transactions_created_at;
DROP INDEX IF EXISTS idx_transactions_account_id;
DROP INDEX IF EXISTS idx_transactions_idempotency;
DROP TABLE IF EXISTS transactions;
