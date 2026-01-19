# Trading Service - Public API Specification

**Service Name**: trading  
**API Type**: Public  
**Version**: 1.0  
**Date**: 2026-01-19  
**Status**: Draft  

---

## 1. Overview

The Trading Service Public API provides endpoints for the core trading functionality of the Swipe Game platform. This API enables external clients (Flutter app) to:

- Request trade proposals with 20-candle price snapshots
- Execute trades with directional predictions (rise/fall)
- View trading history with filtering and pagination
- Retrieve account trading statistics
- Access individual contract details with full candle series

This API is the primary interface for the game's trading mechanics, handling the complete trade lifecycle from proposal generation through execution and portfolio management.

---

## 2. Authentication & Authorization

### V1 Authentication
For V1, the API uses account-based access control:
- Account ID is passed as a path parameter
- Account ownership is verified for all account-specific operations
- Contracts are only accessible by the owning account

### Future Authentication (Phase 2)
- JWT tokens with refresh mechanism
- OAuth 2.0 integration for third-party clients
- Role-based access control

### Authorization Rules
| Resource | Rule |
|----------|------|
| Proposals | Only the account owner can create/execute proposals |
| Contracts | Only the account owner can view their contracts |
| Summary | Only the account owner can view their statistics |

---

## 3. Base Configuration

| Property | Value |
|----------|-------|
| Base URL | `https://api.swipegame.io` |
| Protocol | REST over HTTPS |
| Content-Type | `application/json` |
| Character Encoding | UTF-8 |
| API Version | v1 (URL path versioning) |
| Date Format | ISO 8601 (`YYYY-MM-DDTHH:mm:ss.sssZ`) |
| Monetary Values | Decimal strings with 2 decimal places |
| Currency Format | 3-letter ISO 4217 code (uppercase) |

---

## 4. Table of Endpoints

| Method | Path | Summary |
|--------|------|---------|
| POST | `/v1/accounts/{account_id}/proposals` | Create a new trade proposal |
| POST | `/v1/proposals/{proposal_id}/execute` | Execute a trade with direction |
| GET | `/v1/accounts/{account_id}/contracts` | List account contracts |
| GET | `/v1/accounts/{account_id}/summary` | Get account trading statistics |
| GET | `/v1/contracts/{contract_id}` | Get contract details |

---

## 5. Endpoints & Methods

### 5.1 Create Trade Proposal

**Endpoint ID**: API-TR-P1A  
**Method**: POST  
**Path**: `/v1/accounts/{account_id}/proposals`  
**Purpose**: Generate a new trade proposal with a 20-candle price snapshot

Creates a trade proposal for the specified account. The proposal includes a 20-candle OHLC snapshot generated using Geometric Brownian Motion (GBM) and calculates the potential payout based on the stake. Only one active proposal per account is allowed; creating a new proposal invalidates any previous unused proposal.

#### Path Parameters
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| account_id | string | Yes | Account identifier (SW-prefixed) |

#### Request Body
```json
{
  "stake": "10.00",
  "series": "Vol100"
}
```

| Field | Type | Required | Constraints | Description |
|-------|------|----------|-------------|-------------|
| stake | string | Yes | $1.00 - $1,000.00 | Stake amount as decimal string |
| series | string | Yes | Vol50, Vol100, Vol200, Vol300 | Volatility series to trade |

#### Response (201 Created)
```json
{
  "proposal_id": "prop-a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "account_id": "SW1001",
  "stake": "10.00",
  "series": "Vol100",
  "payout": "18.87",
  "expires_at": "2026-01-19T15:30:00.000Z",
  "candles": [
    {
      "open": "50123.456",
      "high": "50234.567",
      "low": "50012.345",
      "close": "50189.012"
    }
  ],
  "reference_close": "50189.012",
  "created_at": "2026-01-19T15:25:00.000Z"
}
```

| Field | Type | Description |
|-------|------|-------------|
| proposal_id | string | Unique proposal identifier (UUID) |
| account_id | string | Account that owns this proposal |
| stake | string | Stake amount |
| series | string | Selected volatility series |
| payout | string | Potential payout if trade wins (stake / 0.53) |
| expires_at | string | ISO 8601 timestamp when proposal expires (5 minutes from creation) |
| candles | array | Array of 20 OHLC candle objects |
| reference_close | string | Close price of candle 20 (reference for win/loss evaluation) |
| created_at | string | ISO 8601 timestamp of creation |

#### Error Responses
| HTTP Status | Error Code | Description |
|-------------|------------|-------------|
| 400 | ERR-TR-S1A | Invalid stake (outside $1-$1000 range) |
| 400 | ERR-TR-S2B | Invalid series (unknown volatility series) |
| 402 | ERR-TR-B1A | Insufficient balance (balance < stake) |
| 404 | ERR-AC-N1A | Account not found |

#### Example

**Request**
```http
POST /v1/accounts/SW1001/proposals HTTP/1.1
Host: api.swipegame.io
Content-Type: application/json

{
  "stake": "25.00",
  "series": "Vol200"
}
```

**Response**
```http
HTTP/1.1 201 Created
Content-Type: application/json

{
  "proposal_id": "prop-7f3e2d1c-b4a5-6789-cdef-0123456789ab",
  "account_id": "SW1001",
  "stake": "25.00",
  "series": "Vol200",
  "payout": "47.17",
  "expires_at": "2026-01-19T15:30:00.000Z",
  "candles": [
    {"open": "100234.567", "high": "100456.789", "low": "100123.456", "close": "100345.678"},
    {"open": "100345.678", "high": "100567.890", "low": "100234.567", "close": "100456.789"}
  ],
  "reference_close": "100456.789",
  "created_at": "2026-01-19T15:25:00.000Z"
}
```

---

### 5.2 Execute Trade

**Endpoint ID**: API-TR-E2B  
**Method**: POST  
**Path**: `/v1/proposals/{proposal_id}/execute`  
**Purpose**: Execute a trade by specifying the predicted direction

Executes a trade using an existing proposal. The direction (up/down) indicates the trader's prediction. The system generates 20 continuation candles, evaluates the result based on the final close price compared to the reference close, and updates the account balance accordingly.

#### Path Parameters
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| proposal_id | string | Yes | Proposal identifier (UUID) |

#### Request Body
```json
{
  "direction": "up"
}
```

| Field | Type | Required | Constraints | Description |
|-------|------|----------|-------------|-------------|
| direction | string | Yes | "up" or "down" | Predicted price direction |

#### Response (200 OK)
```json
{
  "contract_id": "ctr-b2c3d4e5-f6a7-8901-bcde-f23456789012",
  "account_id": "SW1001",
  "proposal_id": "prop-a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "stake": "10.00",
  "series": "Vol100",
  "direction": "up",
  "result": "won",
  "payout": "18.87",
  "profit": "8.87",
  "reference_close": "50189.012",
  "exit_close": "50312.456",
  "continuation_candles": [
    {
      "open": "50189.012",
      "high": "50267.890",
      "low": "50145.678",
      "close": "50234.567"
    }
  ],
  "balance_after": "508.87",
  "executed_at": "2026-01-19T15:26:30.000Z"
}
```

| Field | Type | Description |
|-------|------|-------------|
| contract_id | string | Unique contract identifier (UUID) |
| account_id | string | Account that owns this contract |
| proposal_id | string | Original proposal ID |
| stake | string | Stake amount wagered |
| series | string | Volatility series traded |
| direction | string | Predicted direction ("up" or "down") |
| result | string | Trade outcome ("won" or "lost") |
| payout | string | Payout amount (stake / 0.53 if won, "0.00" if lost) |
| profit | string | Net profit/loss (payout - stake, negative if lost) |
| reference_close | string | Entry price (close of candle 20) |
| exit_close | string | Exit price (close of candle 40) |
| continuation_candles | array | Array of 20 continuation OHLC candles |
| balance_after | string | Account balance after trade settlement |
| executed_at | string | ISO 8601 timestamp of execution |

#### Win/Loss Evaluation Rules
| Direction | Condition | Result |
|-----------|-----------|--------|
| up | exit_close > reference_close | won |
| up | exit_close <= reference_close | lost |
| down | exit_close < reference_close | won |
| down | exit_close >= reference_close | lost |
| any | exit_close = reference_close | lost (tie rule) |

#### Error Responses
| HTTP Status | Error Code | Description |
|-------------|------------|-------------|
| 400 | ERR-TR-D1A | Invalid direction (must be "up" or "down") |
| 400 | ERR-TR-P3A | Invalid proposal (not found or already used) |
| 410 | ERR-TR-P4B | Proposal expired (older than 5 minutes) |
| 409 | ERR-TR-P5C | Proposal already used for a trade |

#### Example

**Request**
```http
POST /v1/proposals/prop-7f3e2d1c-b4a5-6789-cdef-0123456789ab/execute HTTP/1.1
Host: api.swipegame.io
Content-Type: application/json

{
  "direction": "down"
}
```

**Response**
```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "contract_id": "ctr-9a8b7c6d-5e4f-3210-fedc-ba9876543210",
  "account_id": "SW1001",
  "proposal_id": "prop-7f3e2d1c-b4a5-6789-cdef-0123456789ab",
  "stake": "25.00",
  "series": "Vol200",
  "direction": "down",
  "result": "lost",
  "payout": "0.00",
  "profit": "-25.00",
  "reference_close": "100456.789",
  "exit_close": "100567.890",
  "continuation_candles": [
    {"open": "100456.789", "high": "100567.890", "low": "100345.678", "close": "100567.890"}
  ],
  "balance_after": "475.00",
  "executed_at": "2026-01-19T15:27:45.000Z"
}
```

---

### 5.3 List Account Contracts

**Endpoint ID**: API-TR-L3C  
**Method**: GET  
**Path**: `/v1/accounts/{account_id}/contracts`  
**Purpose**: Retrieve a paginated list of contracts for an account with optional filters

Returns a list of executed trades (contracts) for the specified account. Supports filtering by date range, series type, and result. Results are paginated with a default of 50 items per page.

#### Path Parameters
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| account_id | string | Yes | Account identifier (SW-prefixed) |

#### Query Parameters
| Parameter | Type | Required | Default | Constraints | Description |
|-----------|------|----------|---------|-------------|-------------|
| date_from | string | No | - | ISO 8601 date | Filter contracts from this date |
| date_to | string | No | - | ISO 8601 date | Filter contracts to this date |
| series | string | No | - | Vol50, Vol100, Vol200, Vol300 | Filter by series |
| result | string | No | - | "won" or "lost" | Filter by result |
| limit | integer | No | 50 | 1-100 | Maximum items per page |
| offset | integer | No | 0 | >= 0 | Number of items to skip |

#### Response (200 OK)
```json
{
  "contracts": [
    {
      "contract_id": "ctr-b2c3d4e5-f6a7-8901-bcde-f23456789012",
      "stake": "10.00",
      "series": "Vol100",
      "direction": "up",
      "result": "won",
      "payout": "18.87",
      "profit": "8.87",
      "executed_at": "2026-01-19T15:26:30.000Z"
    }
  ],
  "pagination": {
    "total": 127,
    "limit": 50,
    "offset": 0,
    "has_more": true
  }
}
```

| Field | Type | Description |
|-------|------|-------------|
| contracts | array | Array of contract summary objects |
| contracts[].contract_id | string | Contract identifier |
| contracts[].stake | string | Stake amount |
| contracts[].series | string | Volatility series |
| contracts[].direction | string | Predicted direction |
| contracts[].result | string | Trade outcome |
| contracts[].payout | string | Payout amount |
| contracts[].profit | string | Net profit/loss |
| contracts[].executed_at | string | Execution timestamp |
| pagination.total | integer | Total number of matching contracts |
| pagination.limit | integer | Items per page |
| pagination.offset | integer | Current offset |
| pagination.has_more | boolean | Whether more items exist |

#### Error Responses
| HTTP Status | Error Code | Description |
|-------------|------------|-------------|
| 400 | ERR-TR-F1A | Invalid date range (date_from > date_to) |
| 400 | ERR-TR-F2B | Limit exceeded (> 100) |
| 400 | ERR-TR-F3C | Invalid series filter |
| 400 | ERR-TR-F4D | Invalid result filter |
| 404 | ERR-AC-N1A | Account not found |

#### Example

**Request**
```http
GET /v1/accounts/SW1001/contracts?series=Vol100&result=won&limit=10 HTTP/1.1
Host: api.swipegame.io
```

**Response**
```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "contracts": [
    {
      "contract_id": "ctr-b2c3d4e5-f6a7-8901-bcde-f23456789012",
      "stake": "10.00",
      "series": "Vol100",
      "direction": "up",
      "result": "won",
      "payout": "18.87",
      "profit": "8.87",
      "executed_at": "2026-01-19T15:26:30.000Z"
    },
    {
      "contract_id": "ctr-c3d4e5f6-a7b8-9012-cdef-345678901234",
      "stake": "50.00",
      "series": "Vol100",
      "direction": "down",
      "result": "won",
      "payout": "94.34",
      "profit": "44.34",
      "executed_at": "2026-01-19T14:15:00.000Z"
    }
  ],
  "pagination": {
    "total": 23,
    "limit": 10,
    "offset": 0,
    "has_more": true
  }
}
```

---

### 5.4 Get Account Summary

**Endpoint ID**: API-TR-S4D  
**Method**: GET  
**Path**: `/v1/accounts/{account_id}/summary`  
**Purpose**: Retrieve all-time trading statistics for an account

Returns aggregated trading statistics for the account, including total trades, win rate, and net profit/loss. Statistics are always calculated across all-time data regardless of any filters applied to portfolio views.

#### Path Parameters
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| account_id | string | Yes | Account identifier (SW-prefixed) |

#### Response (200 OK)
```json
{
  "account_id": "SW1001",
  "total_trades": 127,
  "total_wins": 68,
  "total_losses": 59,
  "win_rate": "53.54",
  "total_staked": "2540.00",
  "total_payout": "2716.52",
  "net_profit": "176.52",
  "largest_win": "188.68",
  "largest_loss": "-100.00",
  "current_streak": 3,
  "streak_type": "win",
  "calculated_at": "2026-01-19T15:30:00.000Z"
}
```

| Field | Type | Description |
|-------|------|-------------|
| account_id | string | Account identifier |
| total_trades | integer | Total number of executed trades |
| total_wins | integer | Number of winning trades |
| total_losses | integer | Number of losing trades |
| win_rate | string | Win percentage as decimal string (0.00 - 100.00) |
| total_staked | string | Sum of all stakes |
| total_payout | string | Sum of all payouts |
| net_profit | string | Net profit/loss (total_payout - total_staked) |
| largest_win | string | Largest single win profit |
| largest_loss | string | Largest single loss (negative value) |
| current_streak | integer | Current consecutive win/loss streak |
| streak_type | string | Type of current streak ("win" or "loss") |
| calculated_at | string | ISO 8601 timestamp of calculation |

#### Error Responses
| HTTP Status | Error Code | Description |
|-------------|------------|-------------|
| 404 | ERR-AC-N1A | Account not found |

---

### 5.5 Get Contract Details

**Endpoint ID**: API-TR-C5E  
**Method**: GET  
**Path**: `/v1/contracts/{contract_id}`  
**Purpose**: Retrieve full details of a specific contract including complete candle series

Returns the complete details of a single contract, including the full 40-candle series (20 snapshot + 20 continuation candles). Access is restricted to the account that owns the contract.

#### Path Parameters
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| contract_id | string | Yes | Contract identifier (UUID) |

#### Query Parameters
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| account_id | string | Yes | Account ID for ownership verification |

#### Response (200 OK)
```json
{
  "contract_id": "ctr-b2c3d4e5-f6a7-8901-bcde-f23456789012",
  "account_id": "SW1001",
  "proposal_id": "prop-a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "stake": "10.00",
  "series": "Vol100",
  "direction": "up",
  "result": "won",
  "payout": "18.87",
  "profit": "8.87",
  "reference_close": "50189.012",
  "exit_close": "50312.456",
  "snapshot_candles": [
    {"open": "50000.000", "high": "50123.456", "low": "49987.654", "close": "50100.000"}
  ],
  "continuation_candles": [
    {"open": "50189.012", "high": "50267.890", "low": "50145.678", "close": "50234.567"}
  ],
  "created_at": "2026-01-19T15:25:00.000Z",
  "executed_at": "2026-01-19T15:26:30.000Z"
}
```

| Field | Type | Description |
|-------|------|-------------|
| contract_id | string | Contract identifier |
| account_id | string | Owning account identifier |
| proposal_id | string | Original proposal identifier |
| stake | string | Stake amount |
| series | string | Volatility series |
| direction | string | Predicted direction |
| result | string | Trade outcome |
| payout | string | Payout amount |
| profit | string | Net profit/loss |
| reference_close | string | Entry price (close of candle 20) |
| exit_close | string | Exit price (close of candle 40) |
| snapshot_candles | array | Array of 20 initial OHLC candles |
| continuation_candles | array | Array of 20 continuation OHLC candles |
| created_at | string | Proposal creation timestamp |
| executed_at | string | Trade execution timestamp |

#### Error Responses
| HTTP Status | Error Code | Description |
|-------------|------------|-------------|
| 400 | ERR-TR-A1A | Missing account_id parameter |
| 403 | ERR-TR-A2B | Access denied (contract belongs to different account) |
| 404 | ERR-TR-C6A | Contract not found |

#### Example

**Request**
```http
GET /v1/contracts/ctr-b2c3d4e5-f6a7-8901-bcde-f23456789012?account_id=SW1001 HTTP/1.1
Host: api.swipegame.io
```

---

## 6. Data Models & Schemas

### 6.1 Candle Object

Represents a single OHLC candlestick.

```json
{
  "open": "50000.000",
  "high": "50123.456",
  "low": "49987.654",
  "close": "50100.000"
}
```

| Field | Type | Description |
|-------|------|-------------|
| open | string | Opening price (decimal string, 3 decimal places) |
| high | string | Highest price (decimal string, 3 decimal places) |
| low | string | Lowest price (decimal string, 3 decimal places) |
| close | string | Closing price (decimal string, 3 decimal places) |

### 6.2 Proposal Object

Represents a trade proposal awaiting execution.

| Field | Type | Description |
|-------|------|-------------|
| proposal_id | string | UUID identifier |
| account_id | string | Owning account (SW-prefixed) |
| stake | string | Stake amount (2 decimal places) |
| series | string | Volatility series (Vol50/100/200/300) |
| payout | string | Potential payout (2 decimal places) |
| expires_at | string | ISO 8601 expiration timestamp |
| candles | array | 20 Candle objects |
| reference_close | string | Close price of final candle |
| created_at | string | ISO 8601 creation timestamp |

### 6.3 Contract Object

Represents an executed trade.

| Field | Type | Description |
|-------|------|-------------|
| contract_id | string | UUID identifier |
| account_id | string | Owning account (SW-prefixed) |
| proposal_id | string | Original proposal UUID |
| stake | string | Stake amount (2 decimal places) |
| series | string | Volatility series |
| direction | string | "up" or "down" |
| result | string | "won" or "lost" |
| payout | string | Actual payout (2 decimal places) |
| profit | string | Net profit/loss (2 decimal places) |
| reference_close | string | Entry price (3 decimal places) |
| exit_close | string | Exit price (3 decimal places) |
| snapshot_candles | array | 20 initial Candle objects |
| continuation_candles | array | 20 continuation Candle objects |
| created_at | string | Proposal creation timestamp |
| executed_at | string | Trade execution timestamp |

### 6.4 Contract Summary Object

Lightweight contract representation for list views.

| Field | Type | Description |
|-------|------|-------------|
| contract_id | string | UUID identifier |
| stake | string | Stake amount |
| series | string | Volatility series |
| direction | string | "up" or "down" |
| result | string | "won" or "lost" |
| payout | string | Payout amount |
| profit | string | Net profit/loss |
| executed_at | string | Execution timestamp |

### 6.5 Account Summary Object

Aggregated trading statistics.

| Field | Type | Description |
|-------|------|-------------|
| account_id | string | Account identifier |
| total_trades | integer | Total trade count |
| total_wins | integer | Winning trade count |
| total_losses | integer | Losing trade count |
| win_rate | string | Win percentage (0.00-100.00) |
| total_staked | string | Sum of all stakes |
| total_payout | string | Sum of all payouts |
| net_profit | string | Net profit/loss |
| largest_win | string | Best single trade profit |
| largest_loss | string | Worst single trade loss |
| current_streak | integer | Current streak count |
| streak_type | string | "win" or "loss" |
| calculated_at | string | Calculation timestamp |

### 6.6 Pagination Object

Standard pagination metadata.

| Field | Type | Description |
|-------|------|-------------|
| total | integer | Total matching items |
| limit | integer | Items per page |
| offset | integer | Current offset |
| has_more | boolean | More items available |

---

## 7. Error Handling

### 7.1 Standard Error Format

All error responses follow a consistent structure:

```json
{
  "error": {
    "code": "ERR-TR-S1A",
    "message": "Invalid stake amount",
    "details": "Stake must be between $1.00 and $1,000.00"
  }
}
```

| Field | Type | Description |
|-------|------|-------------|
| error.code | string | Unique error code (ERR-TR-XXX format) |
| error.message | string | Human-readable error message |
| error.details | string | Additional context (optional) |

### 7.2 Trading Service Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| ERR-TR-S1A | 400 | Invalid stake (outside $1-$1000 range) |
| ERR-TR-S2B | 400 | Invalid series (unknown volatility series) |
| ERR-TR-D1A | 400 | Invalid direction (must be "up" or "down") |
| ERR-TR-P3A | 400 | Invalid proposal (not found) |
| ERR-TR-P4B | 410 | Proposal expired |
| ERR-TR-P5C | 409 | Proposal already used |
| ERR-TR-B1A | 402 | Insufficient balance |
| ERR-TR-F1A | 400 | Invalid date range |
| ERR-TR-F2B | 400 | Limit exceeded (> 100) |
| ERR-TR-F3C | 400 | Invalid series filter |
| ERR-TR-F4D | 400 | Invalid result filter |
| ERR-TR-A1A | 400 | Missing account_id parameter |
| ERR-TR-A2B | 403 | Access denied (not contract owner) |
| ERR-TR-C6A | 404 | Contract not found |
| ERR-TR-X9Z | 500 | Internal server error |

### 7.3 Cross-Service Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| ERR-AC-N1A | 404 | Account not found (from accounts service) |

---

## 8. Business Rules

### 8.1 Proposal Rules

| Rule ID | Description |
|---------|-------------|
| BR-TR-Q9R | Proposals expire 5 minutes after creation |
| BR-TR-S0T | Creating a new proposal invalidates any previous unused proposal for the same account |
| BR-TR-U1V | Only one active proposal per account is allowed |

### 8.2 Stake Rules

| Rule ID | Description |
|---------|-------------|
| BR-TR-A4B | Minimum stake is $1.00 |
| BR-TR-C5D | Maximum stake is $1,000.00 |
| BR-TR-E6F | Stake precision must be exactly 2 decimal places |

### 8.3 Payout Rules

| Rule ID | Description |
|---------|-------------|
| BR-TR-K6L | Payout formula: payout = stake / 0.53 (approximately 1.887x stake) |
| BR-TR-M7N | Winning trades receive payout; balance increases by (payout - stake) |
| BR-TR-O8P | Losing trades receive $0.00 payout; stake is forfeited |

### 8.4 Win/Loss Rules

| Rule ID | Description |
|---------|-------------|
| BR-TR-A1B | Direction "up" wins if exit_close > reference_close |
| BR-TR-C2D | Direction "up" loses if exit_close <= reference_close |
| BR-TR-E3F | Direction "down" wins if exit_close < reference_close |
| BR-TR-G4H | Direction "down" loses if exit_close >= reference_close |
| BR-TR-I5J | Tie condition (equal prices) always results in loss |

---

## 9. Integration Guide

### 9.1 Getting Started

1. **Obtain an Account ID**: Contact administrator to create a trading account
2. **Get Account Balance**: Verify funds are available via GET `/v1/accounts/{account_id}`
3. **Request a Proposal**: POST to `/v1/accounts/{account_id}/proposals` with stake and series
4. **Execute Trade**: POST to `/v1/proposals/{proposal_id}/execute` with direction
5. **View Results**: Check updated balance and contract details

### 9.2 Trade Flow Sequence

```
Client                          Trading API                     Accounts API
  |                                  |                               |
  |--POST /proposals---------------->|                               |
  |                                  |--Validate balance------------>|
  |                                  |<--Balance OK------------------|
  |                                  |--Generate GBM candles         |
  |<--201 Created (proposal)---------|                               |
  |                                  |                               |
  |--POST /proposals/{id}/execute--->|                               |
  |                                  |--Debit stake----------------->|
  |                                  |<--Debit OK--------------------|
  |                                  |--Generate continuation        |
  |                                  |--Evaluate result              |
  |                                  |--Credit payout (if won)------>|
  |                                  |<--Credit OK-------------------|
  |<--200 OK (contract)--------------|                               |
```

### 9.3 Best Practices

1. **Handle Expiration**: Proposals expire after 5 minutes; request a new one if expired
2. **Check Balance First**: Verify sufficient funds before requesting proposals
3. **Animate Candles**: Use the 20 continuation candles for 1-second animation (50ms each)
4. **Cache Instruments**: Instrument data rarely changes; cache for performance
5. **Paginate Contracts**: Use limit/offset for portfolio views to manage data volume

### 9.4 Rate Limiting

| Endpoint Type | Rate Limit |
|---------------|------------|
| Proposal creation | 10/minute per account |
| Trade execution | 10/minute per account |
| Portfolio queries | 60/minute per account |
| Contract details | 60/minute per account |

---

## 10. Changelog

| Version | Date | Changes |
|---------|------|---------|
| 1.0 | 2026-01-19 | Initial API specification |

---

## 11. User Story Coverage

| Story ID | Summary | Endpoint(s) |
|----------|---------|-------------|
| US-TR-T3C | View 20-candle snapshot | API-TR-P1A |
| US-TR-T4D | See potential payout | API-TR-P1A |
| US-TR-T5E | 5-minute proposal validity | API-TR-P1A |
| US-TR-T6F | New proposal on settings change | API-TR-P1A |
| US-TR-T7G | Swipe UP for rise | API-TR-E2B |
| US-TR-T8H | Swipe DOWN for fall | API-TR-E2B |
| US-TR-T9I | Instant execution | API-TR-E2B |
| US-TR-T10J | Animate continuation candles | API-TR-E2B |
| US-TR-T11K | Entry/exit markers | API-TR-E2B, API-TR-C5E |
| US-TR-T12L | WIN/LOSS result | API-TR-E2B |
| US-TR-T13M | Profit amount on WIN | API-TR-E2B |
| US-TR-T15O | Loss amount on LOSS | API-TR-E2B |
| US-TR-T18R | View trade history | API-TR-L3C |
| US-TR-T19S | Filter by date range | API-TR-L3C |
| US-TR-T20T | Filter by market/series | API-TR-L3C |
| US-TR-T21U | Filter by result | API-TR-L3C |
| US-TR-T22V | All-time statistics | API-TR-S4D |
| US-TR-T23W | View full 40-candle series | API-TR-C5E |
| US-TR-T45S | Notify on proposal expiry | API-TR-E2B (ERR-TR-P4B) |
| US-TR-T46T | Notify on insufficient balance | API-TR-P1A (ERR-TR-B1A) |
| US-TR-T47U | Notify on invalid stake | API-TR-P1A (ERR-TR-S1A) |
| US-XU-A1C | Admin contract access | API-TR-C5E |
| US-XU-A2D | 40-candle series stored | API-TR-C5E |

---

## 12. Feature Coverage

| Feature ID | Feature Name | Endpoint(s) |
|------------|--------------|-------------|
| FEA-TR-L8K | Trade Proposal Generation | API-TR-P1A |
| FEA-TR-M9J | Trade Execution | API-TR-E2B |
| FEA-TR-T5N | Portfolio Management | API-TR-L3C, API-TR-S4D, API-TR-C5E |
