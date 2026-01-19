# Swipe Game - Unified Product Requirements Document

## Executive Summary

A mobile-first arcade-style platform that gamifies binary options trading through intuitive swipe gestures. Users predict market direction (up/down) on custom volatility indices generated via Geometric Brownian Motion (GBM).

**Target Platform**: Mobile app (iOS, Android, Web via Flutter)  
**Tech Stack**: Flutter (Frontend) + Standalone Backend  
**Authentication**: Phase 2 (not in V1)  
**Trade Type**: Rise/Fall contracts only (fixed, not user-configurable)

---

## Product Overview

### Core Concept
Users play a prediction game where they:
1. View a candlestick chart showing 20 candles (snapshot phase)
2. Swipe UP to predict price rises, or DOWN to predict it falls
3. Watch animated chart continuation showing 20 more candles (result phase)
4. Win/lose based on comparing close of 20th candle vs close of 40th candle
5. Navigate via swipes: LEFT (continue) | RIGHT (settings)

### Win/Loss Evaluation (Critical)
- **Rise Contract**: WIN if close of 40th candle > close of 20th candle (strictly higher)
- **Fall Contract**: WIN if close of 40th candle < close of 20th candle (strictly lower)
- **Tie Rule**: If close of 40th candle = close of 20th candle → LOSS (zero payout)

### Key User Actions
| Gesture | Action |
|---------|--------|
| Swipe UP | Predict market rises (buy Rise contract) |
| Swipe DOWN | Predict market falls (buy Fall contract) |
| Swipe RIGHT | Open settings sheet |
| Swipe LEFT | Continue to next game (result phase only) |

---

## Payout Structure

### Formula
```
payout = stake / probability
```

Where probability includes a **3% commission**.

### Calculation Example
- Base probability: 50% (equal chance up/down)
- Adjusted probability: 50% + 3% = 53%
- For $10 stake: payout = $10 / 0.53 = $18.87 (gross)
- Net win = $18.87 - $10 = $8.87 profit

### Payout Outcomes
| Result | Payout |
|--------|--------|
| WIN | `stake / (0.50 + 0.03)` = ~1.887x stake |
| LOSS | $0 (zero payout) |
| TIE | $0 (treated as loss) |

---

## Custom Volatility Series

The platform generates random price series using Geometric Brownian Motion (GBM). Four series available:

| Series | Initial Value | Volatility | Interest Rate | Quanto Drift | Precision |
|--------|---------------|------------|---------------|--------------|-----------|
| Vol50 | 10,000 | 50% | 0 | 0 | 0.001 |
| Vol100 | 50,000 | 100% | 0 | 0 | 0.001 |
| Vol200 | 100,000 | 200% | 0 | 0 | 0.001 |
| Vol300 | 200,000 | 300% | 0 | 0 | 0.001 |

**Key Rule**: Series are generated on-the-fly per request. Each game round is **independent** (not continuous from previous game).

---

# BACKEND SPECIFICATION

## Architecture Principles

### Strict Rules
1. **Self-Sufficient**: Platform does NOT depend on external services
2. **No Personal Data**: NO email, address, name, or any PII stored
3. **Full Series Storage**: Complete 40-candle series MUST be stored for each trade
4. **Atomic Transactions**: All trade operations must be transactional

### Database
- **Provider**: Supabase
- **Tables**: Accounts, Transactions, Contracts, Proposals

---

## API Endpoints

### 1. Account Management

#### API Overview

| Name | Method | Path | Purpose |
|------|--------|------|---------|
| CreateAccount | POST | `/accounts` | Create new trading account |
| GetAccount | GET | `/accounts/{account_id}` | Get account details and balance |
| Deposit | POST | `/accounts/{account_id}/deposit` | Credit funds to account |
| Withdraw | POST | `/accounts/{account_id}/withdraw` | Debit funds from account |

---

#### CreateAccount
Creates a new trading account.

```
POST /accounts
```

**Request**:
```json
{
  "currency": "USD",
  "external_id": "broker-ref-123"
}
```

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| currency | string | Yes | 3-letter currency code (uppercase) |
| external_id | string | No | External reference for broker integration |

**Response**:
```json
{
  "account_id": "SW1001"
}
```

| Field | Type | Description |
|-------|------|-------------|
| account_id | string | Unique account ID with 'SW' prefix |

---

#### GetAccount
Retrieves account details.

```
GET /accounts/{account_id}
```

**Path Parameters**:
| Parameter | Type | Description |
|-----------|------|-------------|
| account_id | string | Account ID to retrieve |

**Response**:
```json
{
  "account_id": "SW1001",
  "currency": "USD",
  "balance": "1000.00"
}
```

---

#### Deposit
Credits funds to account.

```
POST /accounts/{account_id}/deposit
```

**Path Parameters**:
| Parameter | Type | Description |
|-----------|------|-------------|
| account_id | string | Target account ID |

**Request**:
```json
{
  "amount": "500.00",
  "deposit_id": "uuid-for-idempotency"
}
```

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| amount | string | Yes | Amount with 2 decimal places |
| deposit_id | string | Yes | UUID for idempotency |

**Response**:
```json
{
  "balance": "1500.00",
  "transaction_id": "TXN123456",
  "transaction_time": "2025-01-19T12:00:00Z"
}
```

---

#### Withdraw
Debits funds from account.

```
POST /accounts/{account_id}/withdraw
```

**Path Parameters**:
| Parameter | Type | Description |
|-----------|------|-------------|
| account_id | string | Target account ID |

**Request**:
```json
{
  "amount": "200.00",
  "withdrawal_id": "uuid-for-idempotency"
}
```

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| amount | string | Yes | Amount with 2 decimal places |
| withdrawal_id | string | Yes | UUID for idempotency |

**Response**:
```json
{
  "balance": "1300.00",
  "transaction_id": "TXN123457",
  "transaction_time": "2025-01-19T12:05:00Z"
}
```

---

### 2. Trading Endpoints

#### API Overview

| Name | Method | Path | Purpose |
|------|--------|------|---------|
| SwipeInstruments | GET | `/instruments` | List available trading instruments/series |
| SwipeProposal | POST | `/proposals` | Get 20 candles + proposal ID |
| SwipeTrade | POST | `/trades` | Place trade, get result + 20 continuation candles |
| SwipePortfolio | GET | `/portfolio` | List trades with pagination & summary (no candles) |
| SwipeContract | GET | `/trades/{contract_id}` | Full trade details with 40 candles |

---

#### SwipeInstruments
Retrieve a list of available trading instruments/series.

```
GET /instruments
```

**Response** (200 OK):
```json
{
  "count": 4,
  "instruments": [
    {
      "symbol": "Vol50",
      "name": "Volatility 50 Index",
      "description": "Synthetic index with 50% volatility",
      "initial_value": 10000,
      "volatility": 0.50,
      "precision": 0.001,
      "is_active": true
    },
    {
      "symbol": "Vol100",
      "name": "Volatility 100 Index",
      "description": "Synthetic index with 100% volatility",
      "initial_value": 50000,
      "volatility": 1.00,
      "precision": 0.001,
      "is_active": true
    },
    {
      "symbol": "Vol200",
      "name": "Volatility 200 Index",
      "description": "Synthetic index with 200% volatility",
      "initial_value": 100000,
      "volatility": 2.00,
      "precision": 0.001,
      "is_active": true
    },
    {
      "symbol": "Vol300",
      "name": "Volatility 300 Index",
      "description": "Synthetic index with 300% volatility",
      "initial_value": 200000,
      "volatility": 3.00,
      "precision": 0.001,
      "is_active": true
    }
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| count | integer | Total number of instruments |
| instruments | array | Array of instrument objects |
| instruments[].symbol | string | Series type code (use in SwipeProposal) |
| instruments[].name | string | Display name |
| instruments[].description | string | Brief description |
| instruments[].initial_value | number | Starting value for GBM generation |
| instruments[].volatility | number | Volatility factor (0.50 = 50%) |
| instruments[].precision | number | Price precision |
| instruments[].is_active | boolean | Whether instrument is available for trading |

---

#### SwipeProposal
Request a trade proposal to get the initial chart snapshot before placing a trade.

```
POST /proposals
```

**Request**:
```json
{
  "account_id": "SW1001",
  "series_type": "Vol100",
  "stake": "10.00"
}
```

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| account_id | string | Yes | Trading account |
| series_type | string | Yes | One of: Vol50, Vol100, Vol200, Vol300 |
| stake | string | Yes | Stake amount (min: 1.00, max: 1000.00) |

**Response** (201 Created):
```json
{
  "proposal_id": "PROP_abc123xyz",
  "series_type": "Vol100",
  "stake": "10.00",
  "payout": "18.87",
  "expires_at": "2025-01-19T12:05:00Z",
  "snapshot": [
    {
      "time": 1737288000,
      "open": "50000.123",
      "high": "50010.456",
      "low": "49990.789",
      "close": "50005.234"
    }
    // ... 20 candles total
  ],
  "reference_close": "50005.234"
}
```

| Field | Type | Description |
|-------|------|-------------|
| proposal_id | string | Unique proposal ID (use to execute trade) |
| series_type | string | Volatility series |
| stake | string | Stake amount |
| payout | string | Potential payout if trade wins |
| expires_at | string | ISO timestamp when proposal expires |
| snapshot | array | 20 OHLC candles for preview |
| reference_close | string | Close of 20th candle (entry reference) |

**Error Responses**:
| Status | Code | Description |
|--------|------|-------------|
| 400 | INVALID_SERIES | Unknown series type |
| 400 | INVALID_STAKE | Stake outside allowed range (1-1000) |
| 402 | INSUFFICIENT_BALANCE | Account balance too low for stake |
| 404 | ACCOUNT_NOT_FOUND | Account ID doesn't exist |

**Important Business Rules**:
- Each proposal is tied to a specific `account_id`, `series_type`, and `stake`
- If user changes stake or series in settings, the **current proposal becomes invalid**
- Frontend must request a new proposal when settings change
- Only ONE active (non-expired, non-used) proposal per account at a time
- Creating a new proposal automatically invalidates any previous unused proposal for that account

---

#### SwipeTrade
Execute a trade based on a valid proposal ID. Returns the trade result with continuation candles.

```
POST /trades
```

**Request**:
```json
{
  "proposal_id": "PROP_abc123xyz",
  "direction": "up"
}
```

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| proposal_id | string | Yes | Valid proposal ID from SwipeProposal response |
| direction | string | Yes | Trade prediction: "up" (rise) or "down" (fall) |

**Response** (201 Created):
```json
{
  "contract_id": "CON123456",
  "series_type": "Vol100",
  "direction": "up",
  "stake": "10.00",
  "result": "won",
  "payout": "18.87",
  "profit_loss": "8.87",
  "balance_after": "1008.87",
  "trade_time": "2025-01-19T12:00:01Z",
  "entry_price": "50005.234",
  "exit_price": "50125.789",
  "continuation": [
    {
      "time": 1737288001,
      "open": "50005.234",
      "high": "50015.456",
      "low": "49995.789",
      "close": "50010.234"
    }
    // ... 20 candles (continuation)
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| contract_id | string | Unique contract identifier |
| series_type | string | Volatility series |
| direction | string | Trade direction: "up" or "down" |
| stake | string | Stake amount |
| result | string | Trade outcome: "won" or "lost" |
| payout | string | Payout amount (0 if lost) |
| profit_loss | string | Profit (positive) or loss (negative) |
| balance_after | string | Account balance after settlement |
| trade_time | string | ISO timestamp of trade execution |
| entry_price | string | Close of 20th candle (reference) |
| exit_price | string | Close of 40th candle |
| continuation | array | 20 continuation candles |

**Error Responses**:
| Status | Code | Description |
|--------|------|-------------|
| 400 | INVALID_PROPOSAL | Proposal ID not found or invalid |
| 400 | INVALID_DIRECTION | Direction must be "up" or "down" |
| 402 | INSUFFICIENT_BALANCE | Balance changed since proposal; insufficient funds |
| 410 | PROPOSAL_EXPIRED | Proposal has expired (must request new one) |

---

#### SwipePortfolio
Retrieve a list of all placed trades with summary statistics. Does NOT include candle data (use SwipeContract for full details).

```
GET /portfolio
```

**Query Parameters**:
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| account_id | string | Yes | Trading account |
| limit | integer | No | Max trades to return (default: 50, max: 100) |
| offset | integer | No | Number of trades to skip for pagination (default: 0) |
| date_from | string | No | Filter: ISO timestamp for start date |
| date_to | string | No | Filter: ISO timestamp for end date |
| series_type | string | No | Filter: Specific series (Vol50, Vol100, Vol200, Vol300) |
| result | string | No | Filter: "won" or "lost" |

**Example Request**:
```
GET /portfolio?account_id=SW1001&limit=20&offset=0
```

**Response** (200 OK):
```json
{
  "count": 156,
  "trades": [
    {
      "contract_id": "CON123456",
      "series_type": "Vol100",
      "series_name": "Volatility 100 Index",
      "direction": "up",
      "result": "won",
      "stake": "10.00",
      "profit_loss": "8.87",
      "trade_time": "2025-01-19T12:00:01Z"
    },
    {
      "contract_id": "CON123455",
      "series_type": "Vol200",
      "series_name": "Volatility 200 Index",
      "direction": "down",
      "result": "lost",
      "stake": "25.00",
      "profit_loss": "-25.00",
      "trade_time": "2025-01-19T11:55:00Z"
    }
  ],
  "summary": {
    "total_trades": 156,
    "total_wins": 82,
    "total_losses": 74,
    "win_rate": 52.56,
    "total_profit": "779.00",
    "total_loss": "740.00",
    "net_profit_loss": "39.00"
  },
  "pagination": {
    "limit": 20,
    "offset": 0,
    "has_more": true
  }
}
```

| Field | Type | Description |
|-------|------|-------------|
| count | integer | Total trades matching filters |
| trades | array | Array of trade objects (no candle data) |
| trades[].contract_id | string | Unique trade identifier |
| trades[].series_type | string | Volatility series code |
| trades[].series_name | string | Full series name |
| trades[].direction | string | Trade direction: "up" or "down" |
| trades[].result | string | Trade result: "won" or "lost" |
| trades[].stake | string | Stake amount |
| trades[].profit_loss | string | Profit or loss amount |
| trades[].trade_time | string | ISO timestamp of trade |
| summary.total_trades | integer | Total trades in account |
| summary.total_wins | integer | Number of winning trades |
| summary.total_losses | integer | Number of losing trades |
| summary.win_rate | number | Win percentage (0-100) |
| summary.total_profit | string | Sum of all profits |
| summary.total_loss | string | Sum of all losses |
| summary.net_profit_loss | string | Net P&L |
| pagination.limit | integer | Current limit |
| pagination.offset | integer | Current offset |
| pagination.has_more | boolean | More results available |

**Error Responses**:
| Status | Code | Description |
|--------|------|-------------|
| 400 | INVALID_DATE_RANGE | date_from must be before date_to |
| 400 | LIMIT_EXCEEDED | Limit exceeds maximum allowed (100) |
| 404 | ACCOUNT_NOT_FOUND | Account ID doesn't exist |

---

#### SwipeContract
Get full details of a specific trade including both chart snapshots (initial 20 candles and result 20 candles).

```
GET /trades/{contract_id}
```

**Path Parameters**:
| Parameter | Type | Description |
|-----------|------|-------------|
| contract_id | string | Trade/contract ID to retrieve |

**Query Parameters**:
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| account_id | string | Yes | Trading account (for ownership verification) |

**Example Request**:
```
GET /trades/CON123456?account_id=SW1001
```

**Response** (200 OK):
```json
{
  "contract_id": "CON123456",
  "series_type": "Vol100",
  "series_name": "Volatility 100 Index",
  "direction": "up",
  "result": "won",
  "stake": "10.00",
  "payout": "18.87",
  "profit_loss": "8.87",
  "trade_time": "2025-01-19T12:00:01Z",
  "entry_price": "50005.234",
  "exit_price": "50125.789",
  "snapshot": [
    {
      "time": 1737288000,
      "open": "50000.123",
      "high": "50010.456",
      "low": "49990.789",
      "close": "50005.234"
    }
    // ... 20 candles (initial)
  ],
  "continuation": [
    {
      "time": 1737288001,
      "open": "50005.234",
      "high": "50015.456",
      "low": "49995.789",
      "close": "50010.234"
    }
    // ... 20 candles (result)
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| contract_id | string | Unique trade identifier |
| series_type | string | Volatility series code |
| series_name | string | Full series name |
| direction | string | Trade direction: "up" or "down" |
| result | string | Trade result: "won" or "lost" |
| stake | string | Stake amount |
| payout | string | Payout amount received |
| profit_loss | string | Profit (positive) or loss (negative) |
| trade_time | string | ISO timestamp of trade |
| entry_price | string | Close of 20th candle (reference) |
| exit_price | string | Close of 40th candle |
| snapshot | array | Initial 20 candles before trade |
| continuation | array | Result 20 candles after trade |

**Error Responses**:
| Status | Code | Description |
|--------|------|-------------|
| 404 | CONTRACT_NOT_FOUND | Trade does not exist or access denied |
| 404 | ACCOUNT_NOT_FOUND | Account ID doesn't exist |

---

## Transaction Atomicity

When placing a trade (SwipeTrade), operations must be atomic:

```
BEGIN TRANSACTION
  1. Validate proposal exists, not used, not expired
  2. Validate sufficient balance (may have changed since proposal)
  3. Mark proposal as used
  4. Deduct stake from balance → Create STAKE transaction
  5. Generate 20 continuation candles (from proposal's reference_close)
  6. Evaluate contract result
  7. Create Contract record (with full 40-candle series: proposal snapshot + continuation)
  8. If WIN: Credit payout → Create PAYOUT transaction
  9. If LOSS: Create ZERO transaction (closes contract)
COMMIT
```

### Transaction Types
| Type | Description |
|------|-------------|
| DEPOSIT | External funds added |
| WITHDRAW | External funds removed |
| STAKE | Funds deducted for trade |
| PAYOUT | Winnings credited |
| ZERO | Zero payout (loss/tie) |

All STAKE, PAYOUT, and ZERO transactions must reference the `contract_id`.

---

## Database Schema

### Accounts
```sql
CREATE TABLE accounts (
  id SERIAL PRIMARY KEY,
  account_id VARCHAR(20) UNIQUE NOT NULL,  -- 'SW' + id
  currency VARCHAR(3) NOT NULL,
  balance DECIMAL(18,2) DEFAULT 0,
  external_id VARCHAR(255),
  created_at TIMESTAMP DEFAULT NOW()
);
```

### Transactions
```sql
CREATE TABLE transactions (
  id SERIAL PRIMARY KEY,
  transaction_id VARCHAR(50) UNIQUE NOT NULL,
  account_id VARCHAR(20) REFERENCES accounts(account_id),
  type VARCHAR(20) NOT NULL,  -- DEPOSIT, WITHDRAW, STAKE, PAYOUT, ZERO
  amount DECIMAL(18,2) NOT NULL,
  contract_id VARCHAR(50),  -- NULL for deposits/withdrawals
  idempotency_key VARCHAR(255),
  created_at TIMESTAMP DEFAULT NOW()
);
```

### Contracts
```sql
CREATE TABLE contracts (
  id SERIAL PRIMARY KEY,
  contract_id VARCHAR(50) UNIQUE NOT NULL,
  account_id VARCHAR(20) REFERENCES accounts(account_id),
  series_type VARCHAR(20) NOT NULL,
  direction VARCHAR(10) NOT NULL,  -- 'up' or 'down'
  stake DECIMAL(18,2) NOT NULL,
  entry_price DECIMAL(18,6) NOT NULL,
  exit_price DECIMAL(18,6) NOT NULL,
  result VARCHAR(10) NOT NULL,  -- 'won' or 'lost'
  payout DECIMAL(18,2) NOT NULL,
  ohlcs JSONB NOT NULL,  -- Full 40-candle series
  created_at TIMESTAMP DEFAULT NOW()
);
```

### Proposals
```sql
CREATE TABLE proposals (
  id SERIAL PRIMARY KEY,
  proposal_id VARCHAR(50) UNIQUE NOT NULL,  -- 'PROP_' + uuid
  account_id VARCHAR(20) REFERENCES accounts(account_id),
  series_type VARCHAR(20) NOT NULL,
  stake DECIMAL(18,2) NOT NULL,
  payout DECIMAL(18,2) NOT NULL,
  reference_close DECIMAL(18,6) NOT NULL,
  snapshot JSONB NOT NULL,  -- 20 candles
  expires_at TIMESTAMP NOT NULL,
  used BOOLEAN DEFAULT FALSE,  -- Mark as used after SwipeTrade
  created_at TIMESTAMP DEFAULT NOW()
);

-- Index for efficient lookup and cleanup
CREATE INDEX idx_proposals_expires_at ON proposals(expires_at);
CREATE INDEX idx_proposals_account_id ON proposals(account_id);
```

**Proposal Lifecycle**:
1. Created by SwipeProposal (TTL: 5 minutes recommended)
2. Marked `used=TRUE` when SwipeTrade executes
3. Expired proposals cleaned up by scheduled job

---

## GBM Series Generation

### Algorithm
```python
def generate_gbm_candles(
    initial_value: float,
    volatility: float,
    num_candles: int,
    precision: float = 0.001
) -> List[OHLC]:
    """
    Generate OHLC candles using Geometric Brownian Motion.
    
    S(t+dt) = S(t) * exp((μ - σ²/2)*dt + σ*√dt*Z)
    
    Where:
    - μ = drift (0 for our case)
    - σ = volatility
    - dt = time step
    - Z = standard normal random variable
    """
```

### Candle Generation Rules
- Each candle: Generate 4 price points for O, H, L, C
- Ensure H ≥ max(O, C) and L ≤ min(O, C)
- Apply precision rounding (0.001)
- Close of each candle = Open of next candle

---

## Error Handling

Standard REST API error responses:

```json
{
  "error": {
    "code": "INSUFFICIENT_BALANCE",
    "message": "Account balance insufficient for stake amount"
  }
}
```

### Error Codes
| Code | HTTP Status | Description |
|------|-------------|-------------|
| ACCOUNT_NOT_FOUND | 404 | Account ID doesn't exist |
| INSUFFICIENT_BALANCE | 402 | Balance < stake |
| INVALID_STAKE | 400 | Stake outside allowed range |
| INVALID_SERIES | 400 | Unknown series type |
| INVALID_DIRECTION | 400 | Direction must be "up" or "down" |
| INVALID_PROPOSAL | 400 | Proposal ID not found or invalid |
| PROPOSAL_EXPIRED | 410 | Proposal has expired |
| PROPOSAL_ALREADY_USED | 409 | Proposal already used for a trade |
| INVALID_DATE_RANGE | 400 | date_from must be before date_to |
| LIMIT_EXCEEDED | 400 | Limit exceeds maximum allowed (100) |
| CONTRACT_NOT_FOUND | 404 | Trade does not exist or access denied |
| DUPLICATE_REQUEST | 409 | Idempotency key already used |
| INTERNAL_ERROR | 500 | Server error |

---

## Validation Rules

### Stake Limits
- Minimum: $1.00
- Maximum: $1,000.00
- Precision: 2 decimal places

### Account
- Balance must be ≥ stake to place trade
- Currency: 3-letter uppercase code

---

# FRONTEND SPECIFICATION

## Technical Stack

| Component | Technology |
|-----------|------------|
| Framework | Flutter |
| Platforms | iOS, Android, Web |
| State Management | Riverpod (StateNotifier pattern) |
| UI Components | Quill Design System (Flutter) |
| Chart Rendering | CustomPainter |
| Audio | audioplayers package |
| Routing | go_router |

---

## Platform Restrictions

### Mobile Only
- **Portrait Only**: Landscape shows "Rotate Your Device" screen
- **Mobile Only**: Desktop/tablet (width > 480px) shows "Mobile Only" screen
- Enforced via `MobileOnlyWrapper` component

---

## Screens & Features

### 1. Game Screen (Main)

**Layout**: Full-screen candlestick chart with minimal UI

**Elements**:
- Animated candlestick chart (full-screen)
- Current balance indicator (small, top header)
- Settings access indicator (swipe right hint)
- Swipe-sensitive overlay for gesture detection

**Game Flow**:
```
[Snapshot Phase]
1. Display 20 candles (static)
2. User swipes UP or DOWN

[Result Phase]  
3. Animate 20 continuation candles (50ms per candle = 1 second)
4. Show entry marker at candle 20
5. Show exit marker at candle 40
6. Display result overlay (WIN/LOSS)
7. Update balance
8. User swipes LEFT to continue

[Next Round]
9. Load new independent 20-candle snapshot
10. Repeat
```

**Chart Display**:
- 20 initial candles (snapshot phase)
- 20 animated continuation candles (result phase)
- Entry price marker at candle 20
- Exit price marker at candle 40
- Session highlight showing trade period
- Bullish (green) / Bearish (red) candle colors

---

### 2. Result Overlay

**Triggered**: After 1-second chart animation completes

**WIN Display**:
- Green overlay
- "+$X.XX" profit amount
- Celebration particles (15 particles)
- Updated balance

**LOSS Display**:
- Red overlay
- "-$X.XX" loss amount (stake)
- No particles
- Updated balance

**User Action**: Swipe LEFT to continue to next round

---

### 3. Settings Sheet

**Access**: Swipe RIGHT from game screen or tap header

**Implementation**: Slide-out bottom sheet (not separate screen)

**Sections**:

#### Balance Section
- Current balance (large, prominent)
- Account ID display

#### Trade Settings
| Setting | Control | Range | Default |
|---------|---------|-------|---------|
| Stake Amount | Slider | $1 - $1,000 | $10 |
| Market/Series | Dropdown | Vol50, Vol100, Vol200, Vol300 | Vol100 |

#### App Settings
| Setting | Control | Default |
|---------|---------|---------|
| Theme Mode | Toggle | Light/Dark/System |
| Sound Effects | Toggle | On |
| Haptic Feedback | Toggle | On |

**Note**: Trade type is fixed to Rise/Fall - not user-configurable.

**Close**: Tap outside sheet or swipe LEFT

---

### 4. Game Over Screen

**Triggered**: When balance < $1.00 (minimum stake)

**Display**:
- Final balance
- Option to deposit more funds (future)

---

## Gesture Specifications

### Swipe Detection
| Parameter | Value |
|-----------|-------|
| Minimum distance | 50px |
| Velocity threshold | 100px/s |
| Response time | <100ms |

### Gesture Mapping
| Phase | UP | DOWN | LEFT | RIGHT |
|-------|-----|------|------|-------|
| Snapshot | Buy Rise | Buy Fall | Show hint | Settings |
| Result | - | - | Continue | Settings |

### Visual Feedback
- Directional arrow/indicator on swipe start
- Prevent duplicate trades (lock during animation)

---

## Animation Specifications

### Chart Animation (Result Phase)
- **Duration**: 1 second total
- **Candles**: 20 candles
- **Timing**: 50ms per candle
- **Style**: Sequential reveal, left to right

### Result Overlay
- **Fade in**: 200ms
- **Particles** (win only): 15 particles, 1 second duration

### Transitions
- Settings sheet: Slide from right, 300ms
- Screen transitions: Fade, 200ms

---

## Performance Targets

| Metric | Target |
|--------|--------|
| Initial load | <3 seconds |
| Swipe response | <100ms visual feedback |
| Chart animation | 1 second (20 × 50ms) |
| Memory usage | <100MB |

---

## State Management

### Game State (Riverpod)
```dart
class GameState {
  final GamePhase phase;        // snapshot, animating, result
  final List<OHLC> candles;     // Current candles (20 or 40)
  final String? direction;       // up, down, null
  final TradeResult? result;     // win/loss details
  final double balance;
  final bool isTrading;         // Lock during trade
  final String? proposalId;     // Current active proposal
}
```

### Settings State
```dart
class SettingsState {
  final double stake;
  final String seriesType;
  final ThemeMode theme;
  final bool soundEnabled;
  final bool hapticEnabled;
}
```

**Settings Change Behavior**:
When user changes `stake` or `seriesType`:
1. Invalidate current proposal (set `proposalId = null` in GameState)
2. Automatically fetch new proposal with updated settings
3. Display new chart snapshot

---

## API Integration (Frontend)

### Required Calls
1. **SwipeInstruments**: On app load (get available series for settings dropdown)
2. **SwipeProposal**: On app load and after each round (get 20 candles)
3. **SwipeTrade**: On UP/DOWN swipe (execute trade, get result)
4. **GetAccount**: On app load (refresh balance)

### On Settings Change (stake or series)
1. Invalidate current proposal locally
2. Call **SwipeProposal** with new settings
3. Update chart with new snapshot

### Error Handling (UI)
| Error | User Message | Action |
|-------|--------------|--------|
| INSUFFICIENT_BALANCE | "Insufficient balance" | Show Game Over or reduce stake prompt |
| PROPOSAL_EXPIRED | "Session expired" | Auto-refresh proposal |
| Network error | "Connection lost" | Retry button |
| INVALID_STAKE | "Invalid stake amount" | Reset to default |

---

## Development Phases

### Phase 1: Foundation
- [ ] Flutter app setup
- [ ] Quill Design System integration
- [ ] Basic UI shell (game screen, settings sheet)
- [ ] Mobile/portrait restrictions

### Phase 2: Trading Core
- [ ] API integration (SwipeProposal, SwipeTrade)
- [ ] Candlestick chart rendering
- [ ] Swipe gesture detection
- [ ] Trade flow (place → animate → result)
- [ ] Balance management

### Phase 3: Configuration
- [ ] Settings sheet (stake, series selection)
- [ ] Theme, sound, haptic toggles
- [ ] Local settings persistence
- [ ] Validation and error handling

### Phase 4: Polish
- [ ] Animations (chart, particles, overlays)
- [ ] Sound effects
- [ ] Haptic feedback
- [ ] Error states and edge cases
- [ ] Testing

### Phase 5: Backend Integration
- [ ] Account management endpoints
- [ ] Full API error handling
- [ ] Production deployment

---

## Success Criteria

### Backend Requirements
- [ ] All 4 account endpoints functional (CreateAccount, GetAccount, Deposit, Withdraw)
- [ ] All 5 trading endpoints functional (SwipeInstruments, SwipeProposal, SwipeTrade, SwipePortfolio, SwipeContract)
- [ ] GBM series generation accurate
- [ ] Transaction atomicity verified
- [ ] Full 40-candle series stored per contract
- [ ] Payout calculation correct (3% commission)
- [ ] Idempotency working for deposits/withdrawals
- [ ] Proposal expiration logic working
- [ ] Proposal invalidation on new proposal creation working

### Frontend Requirements
- [ ] Swipe gestures responsive (<100ms)
- [ ] Chart animation smooth (50ms/candle)
- [ ] Win/loss evaluation matches backend
- [ ] Balance updates correctly
- [ ] Settings persist locally
- [ ] Mobile-only, portrait-only enforced
- [ ] Game over at balance < $1

### Integration Requirements
- [ ] Frontend ↔ Backend communication stable
- [ ] Error handling graceful
- [ ] State consistency maintained

---




