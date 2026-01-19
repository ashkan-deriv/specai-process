-- Drop accounts table and related objects
DROP INDEX IF EXISTS idx_accounts_external_id;
DROP SEQUENCE IF EXISTS account_id_seq;
DROP TABLE IF EXISTS accounts;
