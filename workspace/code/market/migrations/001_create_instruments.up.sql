-- Create instruments table for market reference data
CREATE TABLE IF NOT EXISTS instruments (
    symbol         VARCHAR(20) PRIMARY KEY,
    name           VARCHAR(100) NOT NULL,
    description    TEXT NOT NULL,
    volatility     NUMERIC(10,4) NOT NULL,
    initial_value  NUMERIC(20,4) NOT NULL,
    interest_rate  NUMERIC(10,4) NOT NULL DEFAULT 0,
    quanto_drift   NUMERIC(10,4) NOT NULL DEFAULT 0,
    precision      NUMERIC(10,6) NOT NULL DEFAULT 0.001,
    is_active      BOOLEAN NOT NULL DEFAULT true,
    is_default     BOOLEAN NOT NULL DEFAULT false,
    created_at     TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Ensure only one default instrument at a time
CREATE UNIQUE INDEX IF NOT EXISTS idx_instruments_default 
    ON instruments (is_default) 
    WHERE is_default = true;

-- Index for active instruments query
CREATE INDEX IF NOT EXISTS idx_instruments_active 
    ON instruments (is_active);

-- Comment on table
COMMENT ON TABLE instruments IS 'Reference data for tradeable volatility instruments';
COMMENT ON COLUMN instruments.symbol IS 'Unique instrument identifier (e.g., Vol50, Vol100)';
COMMENT ON COLUMN instruments.volatility IS 'Annual volatility factor as decimal (e.g., 0.50 = 50%)';
COMMENT ON COLUMN instruments.initial_value IS 'Starting price value for GBM generation';
COMMENT ON COLUMN instruments.interest_rate IS 'Interest rate parameter for GBM (always 0)';
COMMENT ON COLUMN instruments.quanto_drift IS 'Quanto drift parameter for GBM (always 0)';
COMMENT ON COLUMN instruments.precision IS 'Price precision for rounding';
COMMENT ON COLUMN instruments.is_default IS 'Whether this is the default instrument (Vol100)';
