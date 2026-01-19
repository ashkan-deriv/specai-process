-- Rollback: Drop instruments table and related indexes
DROP INDEX IF EXISTS idx_instruments_active;
DROP INDEX IF EXISTS idx_instruments_default;
DROP TABLE IF EXISTS instruments;
