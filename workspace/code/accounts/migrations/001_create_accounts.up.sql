-- Create accounts table
CREATE TABLE IF NOT EXISTS accounts (
    id VARCHAR(20) PRIMARY KEY,
    currency CHAR(3) NOT NULL,
    balance DECIMAL(15,2) NOT NULL DEFAULT 0.00,
    external_id VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    CONSTRAINT chk_balance_non_negative CHECK (balance >= 0),
    CONSTRAINT chk_currency_uppercase CHECK (currency = UPPER(currency))
);

-- Create sequence for account IDs (starts at 1001 for SW1001)
CREATE SEQUENCE IF NOT EXISTS account_id_seq START 1001;

-- Index for external_id lookups
CREATE INDEX IF NOT EXISTS idx_accounts_external_id ON accounts(external_id) WHERE external_id IS NOT NULL;
