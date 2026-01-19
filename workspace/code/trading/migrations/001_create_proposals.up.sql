-- Create proposals table for trade proposals
CREATE TABLE IF NOT EXISTS proposals (
    id VARCHAR(50) PRIMARY KEY,
    account_id VARCHAR(20) NOT NULL,
    stake DECIMAL(15,2) NOT NULL,
    series VARCHAR(20) NOT NULL,
    payout DECIMAL(15,2) NOT NULL,
    candles JSONB NOT NULL,
    reference_close DECIMAL(20,3) NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Business constraints
    CONSTRAINT chk_proposals_stake_positive CHECK (stake > 0),
    CONSTRAINT chk_proposals_stake_max CHECK (stake <= 1000.00),
    CONSTRAINT chk_proposals_series_valid CHECK (series IN ('Vol50', 'Vol100', 'Vol200', 'Vol300'))
);

-- One active proposal per account (enforced by unique index)
CREATE UNIQUE INDEX IF NOT EXISTS idx_proposals_account ON proposals(account_id);

-- Index for cleaning up expired proposals
CREATE INDEX IF NOT EXISTS idx_proposals_expires ON proposals(expires_at);

-- Add comment
COMMENT ON TABLE proposals IS 'Trade proposals awaiting execution with 20-candle snapshots';
