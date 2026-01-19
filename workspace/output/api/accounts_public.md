# Accounts Public API Specification

**Version**: 1.0  
**Date**: 2026-01-19  
**Status**: Draft  
**Service**: accounts  
**API Type**: Public  

---

## 1. OVERVIEW

The Accounts Public API provides endpoints for managing trading accounts within the Swipe Game platform. This API enables account creation, balance queries, and fund operations (deposits and withdrawals) for the arcade-style binary options trading game.

### Target Consumers
- Flutter mobile application (iOS, Android, Web)
- Administrative tools for account management

### Scope
- Account lifecycle management
- Balance queries
- Fund deposit and withdrawal operations
- Transaction record creation for audit

---

## 2. AUTHENTICATION & AUTHORIZATION

### Authentication Method
For V1, the API uses **account-based access control** where the `account_id` serves as the identifier. Full JWT authentication is planned for Phase 2.

### V1 Authorization Model
Since V1 does not implement full authentication, the following simplified model applies:

| Operation | V1 Authorization | Notes |
|-----------|-----------------|-------|
| Create Account | None (public endpoint) | Rate limited to prevent abuse |
| Get Account | Account ID must exist | Caller must know valid account_id |
| Deposit Funds | Account ID must exist | Admin-only in production via deployment access |
| Withdraw Funds | Account ID must exist | Admin-only in production via deployment access |

**V1 Security Note**: Deposit and withdraw operations are protected through:
- Deployment-level access control (not exposed to public internet)
- Rate limiting per IP address
- Audit logging of all operations

Full role-based access control with JWT authentication will be implemented in Phase 2.

### Security Headers
```
X-Request-ID: <uuid>  # Optional, for request tracing
```

---

## 3. BASE CONFIGURATION

| Configuration | Value |
|---------------|-------|
| Base URL | `https://api.swipegame.io` |
| API Version | v1 |
| Protocol | HTTPS (TLS 1.3+) |
| Content Type | `application/json` |
| Character Encoding | UTF-8 |
| Date Format | ISO 8601 (`YYYY-MM-DDTHH:mm:ss.sssZ`) |
| Currency Format | 3-letter ISO 4217 code (uppercase) |
| Monetary Values | Decimal with 2 decimal places |

### Versioning Strategy
- URL path versioning: `/v1/accounts`
- Breaking changes will increment version: `/v2/accounts`
- Deprecation notice: 6 months before version sunset

---

## 4. TABLE OF ENDPOINTS

| Method | Path | Summary | Endpoint ID |
|--------|------|---------|-------------|
| POST | `/v1/accounts` | Create new trading account | API-AC-R4K |
| GET | `/v1/accounts/{account_id}` | Get account details and balance | API-AC-N7P |
| POST | `/v1/accounts/{account_id}/deposit` | Deposit funds to account | API-AC-D3M |
| POST | `/v1/accounts/{account_id}/withdraw` | Withdraw funds from account | API-AC-W8L |

---

## 5. ENDPOINTS & METHODS

### 5.1 Create Account

**Endpoint ID**: `API-AC-R4K`  
**Method**: `POST`  
**Path**: `/v1/accounts`  

#### Purpose
Creates a new trading account with a unique SW-prefixed identifier. The account is created with a zero balance and must be funded via deposit before trading.

#### Request Headers
| Header | Required | Description |
|--------|----------|-------------|
| Content-Type | Yes | Must be `application/json` |
| X-Request-ID | No | Client-generated UUID for tracing |

#### Request Body
```json
{
  "currency": "USD",
  "external_id": "broker-12345"
}
```

| Field | Type | Required | Description | Validation |
|-------|------|----------|-------------|------------|
| currency | string | Yes | 3-letter ISO 4217 currency code | Uppercase, exactly 3 characters, must be valid ISO 4217 (e.g., USD, EUR, GBP) |
| external_id | string | No | Optional identifier for broker integration | Max 100 characters, alphanumeric with hyphens/underscores |

#### Response
**Status**: `201 Created`

```json
{
  "id": "SW1001",
  "currency": "USD",
  "balance": "0.00",
  "external_id": "broker-12345",
  "created_at": "2026-01-19T14:00:00.000Z"
}
```

| Field | Type | Description |
|-------|------|-------------|
| id | string | Unique account ID with SW prefix |
| currency | string | Account currency code |
| balance | string | Current balance as decimal string |
| external_id | string | Optional broker identifier (null if not provided) |
| created_at | string | ISO 8601 timestamp of account creation |

#### Error Responses

| Status | Error Code | Description |
|--------|------------|-------------|
| 400 | ERR-AC-V2L | Invalid currency code |
| 400 | ERR-AC-X5N | External ID exceeds maximum length |
| 500 | ERR-AC-S9Q | Internal server error |

#### Example

**Request**:
```http
POST /v1/accounts HTTP/1.1
Host: api.swipegame.io
Content-Type: application/json

{
  "currency": "USD"
}
```

**Response**:
```http
HTTP/1.1 201 Created
Content-Type: application/json

{
  "id": "SW1001",
  "currency": "USD",
  "balance": "0.00",
  "external_id": null,
  "created_at": "2026-01-19T14:00:00.000Z"
}
```

#### User Stories Coverage
- US-AC-A1A: Create new trading account
- US-AC-A2B: Unique ID with SW prefix
- US-AC-A3C: Set currency at creation
- US-AC-A4D: Optional external_id for broker

---

### 5.2 Get Account

**Endpoint ID**: `API-AC-N7P`  
**Method**: `GET`  
**Path**: `/v1/accounts/{account_id}`  

#### Purpose
Retrieves account details including current balance. This endpoint is used by the frontend to display balance in the game header.

#### Path Parameters
| Parameter | Type | Description | Validation |
|-----------|------|-------------|------------|
| account_id | string | Account ID with SW prefix | Must match pattern `SW[0-9]+` (e.g., SW1001, SW12345) |

#### Request Headers
| Header | Required | Description |
|--------|----------|-------------|
| X-Request-ID | No | Client-generated UUID for tracing |

#### Response
**Status**: `200 OK`

```json
{
  "id": "SW1001",
  "currency": "USD",
  "balance": "150.00",
  "external_id": "broker-12345",
  "created_at": "2026-01-19T14:00:00.000Z"
}
```

| Field | Type | Description |
|-------|------|-------------|
| id | string | Account ID with SW prefix |
| currency | string | Account currency code |
| balance | string | Current balance as decimal string |
| external_id | string | Optional broker identifier (null if not provided) |
| created_at | string | ISO 8601 timestamp of account creation |

#### Error Responses

| Status | Error Code | Description |
|--------|------------|-------------|
| 404 | ERR-AC-K8M | Account not found |
| 500 | ERR-AC-S9Q | Internal server error |

#### User Stories Coverage
- US-AC-T1A: View current account balance
- US-AC-A5E: Query account balance

---

### 5.3 Deposit Funds

**Endpoint ID**: `API-AC-D3M`  
**Method**: `POST`  
**Path**: `/v1/accounts/{account_id}/deposit`  

#### Purpose
Deposits funds to an account. This operation is idempotent via the `idempotency_key` field. Deposits are immediately available for trading.

#### Path Parameters
| Parameter | Type | Description | Validation |
|-----------|------|-------------|------------|
| account_id | string | Account ID with SW prefix | Must start with "SW" |

#### Request Headers
| Header | Required | Description |
|--------|----------|-------------|
| Content-Type | Yes | Must be `application/json` |
| X-Request-ID | No | Client-generated UUID for tracing |

#### Request Body
```json
{
  "amount": "100.00",
  "idempotency_key": "550e8400-e29b-41d4-a716-446655440000"
}
```

| Field | Type | Required | Description | Validation |
|-------|------|----------|-------------|------------|
| amount | string | Yes | Amount to deposit as decimal string | Must be > 0, max 2 decimal places, max 1,000,000.00 |
| idempotency_key | string | Yes | UUID to prevent duplicate operations | Valid UUIDv4 format (8-4-4-4-12 hex pattern) |

#### Response
**Status**: `200 OK`

```json
{
  "transaction_id": "TXN-AC-A1B2C3",
  "account_id": "SW1001",
  "type": "DEPOSIT",
  "amount": "100.00",
  "balance_after": "250.00",
  "reference_id": "550e8400-e29b-41d4-a716-446655440000",
  "created_at": "2026-01-19T14:30:00.000Z"
}
```

| Field | Type | Description |
|-------|------|-------------|
| transaction_id | string | Unique transaction identifier |
| account_id | string | Account ID |
| type | string | Transaction type (always "DEPOSIT") |
| amount | string | Deposited amount |
| balance_after | string | Account balance after deposit |
| reference_id | string | The idempotency key used for this transaction |
| created_at | string | ISO 8601 timestamp of transaction |

#### Idempotency Behavior
- If the same `idempotency_key` is used for the same account, the original transaction is returned
- Response includes the same `transaction_id` and `balance_after` as the original request
- HTTP status remains `200 OK` for idempotent replays

#### Error Responses

| Status | Error Code | Description |
|--------|------------|-------------|
| 400 | ERR-AC-A7B | Invalid amount format |
| 400 | ERR-AC-B8C | Invalid idempotency key format |
| 404 | ERR-AC-K8M | Account not found |
| 409 | ERR-AC-D1E | Idempotency key already used for different operation |
| 500 | ERR-AC-S9Q | Internal server error |

#### Example

**Request**:
```http
POST /v1/accounts/SW1001/deposit HTTP/1.1
Host: api.swipegame.io
Content-Type: application/json

{
  "amount": "100.00",
  "idempotency_key": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Response**:
```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "transaction_id": "TXN-AC-A1B2C3",
  "account_id": "SW1001",
  "type": "DEPOSIT",
  "amount": "100.00",
  "balance_after": "250.00",
  "reference_id": "550e8400-e29b-41d4-a716-446655440000",
  "created_at": "2026-01-19T14:30:00.000Z"
}
```

#### User Stories Coverage
- US-AC-A6F: Deposit funds to account
- US-AC-A9I: Deposit idempotency
- US-AC-A11K: Create transaction record
- US-AC-A12L: Response with balance and transaction ID
- US-XU-F1A: Deposit immediately available

---

### 5.4 Withdraw Funds

**Endpoint ID**: `API-AC-W8L`  
**Method**: `POST`  
**Path**: `/v1/accounts/{account_id}/withdraw`  

#### Purpose
Withdraws funds from an account. This operation validates sufficient balance and is idempotent via the `idempotency_key` field.

#### Path Parameters
| Parameter | Type | Description | Validation |
|-----------|------|-------------|------------|
| account_id | string | Account ID with SW prefix | Must start with "SW" |

#### Request Headers
| Header | Required | Description |
|--------|----------|-------------|
| Content-Type | Yes | Must be `application/json` |
| X-Request-ID | No | Client-generated UUID for tracing |

#### Request Body
```json
{
  "amount": "50.00",
  "idempotency_key": "660e8400-e29b-41d4-a716-446655440001"
}
```

| Field | Type | Required | Description | Validation |
|-------|------|----------|-------------|------------|
| amount | string | Yes | Amount to withdraw as decimal string | Must be > 0, max 2 decimal places, max 1,000,000.00 |
| idempotency_key | string | Yes | UUID to prevent duplicate operations | Valid UUIDv4 format (8-4-4-4-12 hex pattern) |

#### Response
**Status**: `200 OK`

```json
{
  "transaction_id": "TXN-AC-D4E5F6",
  "account_id": "SW1001",
  "type": "WITHDRAW",
  "amount": "50.00",
  "balance_after": "200.00",
  "reference_id": "660e8400-e29b-41d4-a716-446655440001",
  "created_at": "2026-01-19T15:00:00.000Z"
}
```

| Field | Type | Description |
|-------|------|-------------|
| transaction_id | string | Unique transaction identifier |
| account_id | string | Account ID |
| type | string | Transaction type (always "WITHDRAW") |
| amount | string | Withdrawn amount |
| balance_after | string | Account balance after withdrawal |
| reference_id | string | The idempotency key used for this transaction |
| created_at | string | ISO 8601 timestamp of transaction |

#### Idempotency Behavior
- If the same `idempotency_key` is used for the same account, the original transaction is returned
- Response includes the same `transaction_id` and `balance_after` as the original request
- HTTP status remains `200 OK` for idempotent replays

#### Error Responses

| Status | Error Code | Description |
|--------|------------|-------------|
| 400 | ERR-AC-A7B | Invalid amount format |
| 400 | ERR-AC-B8C | Invalid idempotency key format |
| 402 | ERR-AC-F2G | Insufficient balance |
| 404 | ERR-AC-K8M | Account not found |
| 409 | ERR-AC-D1E | Idempotency key already used for different operation |
| 500 | ERR-AC-S9Q | Internal server error |

#### Example

**Request**:
```http
POST /v1/accounts/SW1001/withdraw HTTP/1.1
Host: api.swipegame.io
Content-Type: application/json

{
  "amount": "50.00",
  "idempotency_key": "660e8400-e29b-41d4-a716-446655440001"
}
```

**Response**:
```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "transaction_id": "TXN-AC-D4E5F6",
  "account_id": "SW1001",
  "type": "WITHDRAW",
  "amount": "50.00",
  "balance_after": "200.00",
  "reference_id": "660e8400-e29b-41d4-a716-446655440001",
  "created_at": "2026-01-19T15:00:00.000Z"
}
```

#### User Stories Coverage
- US-AC-A7G: Withdraw funds from account
- US-AC-A8H: Reject withdrawal if insufficient balance
- US-AC-A10J: Withdraw idempotency
- US-AC-A11K: Create transaction record
- US-AC-A12L: Response with balance and transaction ID

---

## 6. DATA MODELS & SCHEMAS

### 6.1 Account

The primary entity representing a trading account.

```json
{
  "id": "SW1001",
  "currency": "USD",
  "balance": "150.00",
  "external_id": "broker-12345",
  "created_at": "2026-01-19T14:00:00.000Z"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | Unique account ID with SW prefix |
| currency | string | Yes | 3-letter ISO 4217 currency code |
| balance | string | Yes | Current balance as decimal string with 2 decimal places |
| external_id | string | No | Optional external identifier for broker integration |
| created_at | string | Yes | ISO 8601 timestamp of account creation |

### 6.2 Transaction

Represents an immutable financial transaction record.

```json
{
  "transaction_id": "TXN-AC-A1B2C3",
  "account_id": "SW1001",
  "type": "DEPOSIT",
  "amount": "100.00",
  "balance_after": "250.00",
  "reference_id": "550e8400-e29b-41d4-a716-446655440000",
  "created_at": "2026-01-19T14:30:00.000Z"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| transaction_id | string | Yes | Unique transaction identifier |
| account_id | string | Yes | Associated account ID |
| type | string | Yes | Transaction type: DEPOSIT, WITHDRAW, STAKE, PAYOUT, ZERO |
| amount | string | Yes | Transaction amount as decimal string |
| balance_after | string | Yes | Account balance after this transaction |
| reference_id | string | Yes | Idempotency key or contract ID for reference |
| created_at | string | Yes | ISO 8601 timestamp of transaction |

### 6.3 Transaction Types

| Type | Description | Source |
|------|-------------|--------|
| DEPOSIT | External funds added to account | Admin operation |
| WITHDRAW | External funds removed from account | Admin operation |
| STAKE | Funds deducted for trade | Trading module |
| PAYOUT | Winnings credited to account | Trading module |
| ZERO | Zero payout recorded (loss/tie) | Trading module |

### 6.4 Create Account Request

```json
{
  "currency": "USD",
  "external_id": "broker-12345"
}
```

| Field | Type | Required | Validation |
|-------|------|----------|------------|
| currency | string | Yes | 3 uppercase letters, ISO 4217 |
| external_id | string | No | Max 100 characters |

### 6.5 Deposit/Withdraw Request

```json
{
  "amount": "100.00",
  "idempotency_key": "550e8400-e29b-41d4-a716-446655440000"
}
```

| Field | Type | Required | Validation |
|-------|------|----------|------------|
| amount | string | Yes | Positive decimal, max 2 decimal places |
| idempotency_key | string | Yes | Valid UUID format |

---

## 7. ERROR HANDLING

### 7.1 Standard Error Response Format

All errors follow a consistent JSON structure:

```json
{
  "error": {
    "code": "ERR-AC-K8M",
    "message": "Account not found",
    "details": {
      "account_id": "SW9999"
    }
  }
}
```

| Field | Type | Description |
|-------|------|-------------|
| error.code | string | Unique error code for programmatic handling |
| error.message | string | Human-readable error description |
| error.details | object | Optional additional context |

### 7.2 Error Code Reference

| Error Code | HTTP Status | Message | Description |
|------------|-------------|---------|-------------|
| ERR-AC-V2L | 400 | Invalid currency code | Currency must be 3 uppercase letters |
| ERR-AC-X5N | 400 | External ID too long | external_id exceeds 100 characters |
| ERR-AC-A7B | 400 | Invalid amount format | Amount must be positive decimal with max 2 decimal places |
| ERR-AC-B8C | 400 | Invalid idempotency key | idempotency_key must be valid UUID format |
| ERR-AC-F2G | 402 | Insufficient balance | Account balance is less than requested amount |
| ERR-AC-K8M | 404 | Account not found | No account exists with the specified ID |
| ERR-AC-D1E | 409 | Duplicate request | Idempotency key was used for a different operation |
| ERR-AC-S9Q | 500 | Internal server error | Unexpected server error |

### 7.3 HTTP Status Code Usage

| Status Code | Usage |
|-------------|-------|
| 200 OK | Successful GET, successful idempotent POST |
| 201 Created | Successful account creation |
| 400 Bad Request | Invalid request parameters or body |
| 402 Payment Required | Insufficient balance for operation |
| 404 Not Found | Resource does not exist |
| 409 Conflict | Idempotency key conflict |
| 500 Internal Server Error | Unexpected server error |

---

## 8. INTEGRATION GUIDE

### 8.1 Getting Started

1. **Create an Account**
   ```bash
   curl -X POST https://api.swipegame.io/v1/accounts \
     -H "Content-Type: application/json" \
     -d '{"currency": "USD"}'
   ```

2. **Fund the Account**
   ```bash
   curl -X POST https://api.swipegame.io/v1/accounts/SW1001/deposit \
     -H "Content-Type: application/json" \
     -d '{"amount": "100.00", "idempotency_key": "your-uuid-here"}'
   ```

3. **Check Balance**
   ```bash
   curl https://api.swipegame.io/v1/accounts/SW1001
   ```

### 8.2 Best Practices

#### Idempotency
- Always generate a unique UUID for each distinct operation
- Store the idempotency_key with pending operations for retry scenarios
- If a request times out, retry with the same idempotency_key
- Use UUIDv4 for generating idempotency keys

#### Balance Management
- Poll the GET account endpoint to refresh balance display
- The balance in transaction responses is the authoritative post-operation balance
- Game over state should be triggered when balance < $1.00

#### Error Handling
- Check error codes programmatically, not error messages
- Display user-friendly messages based on error codes
- Implement exponential backoff for 500 errors

### 8.3 Rate Limiting

| Endpoint | Rate Limit |
|----------|------------|
| POST /v1/accounts | 10 requests/minute |
| GET /v1/accounts/{id} | 60 requests/minute |
| POST /v1/accounts/{id}/deposit | 30 requests/minute |
| POST /v1/accounts/{id}/withdraw | 30 requests/minute |

Rate limit headers:
```
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 45
X-RateLimit-Reset: 1706104800
```

---

## 9. CHANGELOG

| Version | Date | Changes |
|---------|------|---------|
| 1.0 | 2026-01-19 | Initial API specification |
| 1.0.1 | 2026-01-19 | Added reference_id to transaction responses, clarified V1 authorization model, improved validation rules |

---

## APPENDIX: USER STORY COVERAGE

| User Story | Endpoint | Status |
|------------|----------|--------|
| US-AC-T1A: View current balance | GET /v1/accounts/{id} | ✓ Covered |
| US-AC-A1A: Create trading account | POST /v1/accounts | ✓ Covered |
| US-AC-A2B: Unique SW-prefixed ID | POST /v1/accounts | ✓ Covered |
| US-AC-A3C: Set currency at creation | POST /v1/accounts | ✓ Covered |
| US-AC-A4D: Optional external_id | POST /v1/accounts | ✓ Covered |
| US-AC-A5E: Query account balance | GET /v1/accounts/{id} | ✓ Covered |
| US-AC-A6F: Deposit funds | POST /v1/accounts/{id}/deposit | ✓ Covered |
| US-AC-A7G: Withdraw funds | POST /v1/accounts/{id}/withdraw | ✓ Covered |
| US-AC-A8H: Reject insufficient withdrawal | POST /v1/accounts/{id}/withdraw | ✓ Covered |
| US-AC-A9I: Deposit idempotency | POST /v1/accounts/{id}/deposit | ✓ Covered |
| US-AC-A10J: Withdraw idempotency | POST /v1/accounts/{id}/withdraw | ✓ Covered |
| US-AC-A11K: Transaction records | POST /v1/accounts/{id}/deposit, withdraw | ✓ Covered |
| US-AC-A12L: Response with balance/tx ID | POST /v1/accounts/{id}/deposit, withdraw | ✓ Covered |
| US-XU-F1A: Deposit immediately available | POST /v1/accounts/{id}/deposit | ✓ Covered |
