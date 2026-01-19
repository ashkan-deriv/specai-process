-- Create contracts table for executed trades
CREATE TABLE IF NOT EXISTS contracts (
    id VARCHAR(50) PRIMARY KEY,
    account_id VARCHAR(20) NOT NULL,
    proposal_id VARCHAR(50) NOT NULL,
    stake DECIMAL(15,2) NOT NULL,
    series VARCHAR(20) NOT NULL,
    direction VARCHAR(10) NOT NULL,
    result VARCHAR(10) NOT NULL,
    payout DECIMAL(15,2) NOT NULL,
    profit DECIMAL(15,2) NOT NULL,
    reference_close DECIMAL(20,3) NOT NULL,
    exit_close DECIMAL(20,3) NOT NULL,
    snapshot_candles JSONB NOT NULL,
    continuation_candles JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    executed_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Business constraints
    CONSTRAINT chk_contracts_direction_valid CHECK (direction IN ('up', 'down')),
    CONSTRAINT chk_contracts_result_valid CHECK (result IN ('won', 'lost')),
    CONSTRAINT chk_contracts_series_valid CHECK (series IN ('Vol50', 'Vol100', 'Vol200', 'Vol300'))
);

-- Index for portfolio queries (account's contracts)
CREATE INDEX IF NOT EXISTS idx_contracts_account ON contracts(account_id);

-- Composite index for portfolio queries with date ordering
CREATE INDEX IF NOT EXISTS idx_contracts_account_executed ON contracts(account_id, executed_at DESC);

-- Index for filtering by series
CREATE INDEX IF NOT EXISTS idx_contracts_account_series ON contracts(account_id, series);

-- Index for filtering by result
CREATE INDEX IF NOT EXISTS idx_contracts_account_result ON contracts(account_id, result);

-- Add comment
COMMENT ON TABLE contracts IS 'Executed trades with complete 40-candle series and results';
