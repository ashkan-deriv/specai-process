-- Create transactions table for audit trail
CREATE TABLE IF NOT EXISTS transactions (
    id VARCHAR(20) PRIMARY KEY,
    account_id VARCHAR(20) NOT NULL REFERENCES accounts(id),
    type VARCHAR(10) NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    balance_after DECIMAL(15,2) NOT NULL,
    reference_id VARCHAR(100) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    CONSTRAINT chk_type_valid CHECK (type IN ('DEPOSIT', 'WITHDRAW', 'STAKE', 'PAYOUT', 'ZERO')),
    CONSTRAINT chk_amount_non_negative CHECK (amount >= 0)
);

-- Unique index for idempotency (reference_id per account)
CREATE UNIQUE INDEX IF NOT EXISTS idx_transactions_idempotency ON transactions(account_id, reference_id);

-- Index for listing transactions by account
CREATE INDEX IF NOT EXISTS idx_transactions_account_id ON transactions(account_id);

-- Index for time-based queries
CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON transactions(created_at);
