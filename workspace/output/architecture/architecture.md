# Service Architecture - Swipe Game
## Mobile-First Arcade Trading Platform

**Version**: 1.0  
**Date**: 2026-01-19  
**Status**: Draft  

---

# 1. EXECUTIVE SUMMARY

This document defines the service architecture for the Swipe Game platform—a mobile-first arcade-style binary options trading game. Based on a PRD complexity score of **5/10**, the architecture follows a **Modular Monolith** pattern, providing clear domain separation while maintaining operational simplicity.

The system consists of:
- **Backend**: A single Go application with three internal modules (accounts, trading, market)
- **Frontend**: A Flutter mobile application for iOS, Android, and Web
- **Database**: Single PostgreSQL instance with logical table separation

This architecture balances maintainability with simplicity, appropriate for a V1 product with moderate complexity. The modular structure enables future decomposition into microservices if scaling demands require it.

---

# 2. SERVICE ARCHITECTURE OVERVIEW

## 2.1 Architecture Style

**Pattern**: Modular Monolith  
**Rationale**: 
- PRD complexity score of 5/10 falls within the 4-7 range
- Per workspace preferences, this maps to "Modular monolith"
- Single deployment unit reduces operational complexity
- Clear module boundaries enable future decomposition
- Atomic transactions across domains remain straightforward

## 2.2 Technology Stack

| Layer | Technology | Rationale |
|-------|------------|-----------|
| Backend Language | Go | Workspace preference; excellent concurrency, strong typing |
| Web Framework | Gin | Workspace preference; lightweight, fast, idiomatic Go |
| Database | PostgreSQL | Workspace preference; robust, JSONB for candle storage |
| Frontend | Flutter | PRD specification; cross-platform mobile/web |
| State Management | Riverpod | PRD specification; modern Flutter pattern |
| API Style | REST | Workspace preference; OpenAPI 3.0 documentation |
| Containerization | Docker | Workspace preference; consistent deployments |
| CI/CD | GitHub Actions | PRD specification; automation |
| Cloud | AWS | PRD specification; self-managed PostgreSQL |

## 2.3 Architecture Diagram

```mermaid
graph TB
    subgraph "Client Layer"
        Flutter[Flutter App<br/>iOS/Android/Web]
    end
    
    subgraph "Backend Monolith"
        API[API Router<br/>Gin HTTP Server]
        
        subgraph "accounts module"
            ACC_API[Account Handlers]
            ACC_BIZ[Account Service]
            ACC_REPO[Account Repository]
        end
        
        subgraph "trading module"
            TRD_API[Trading Handlers]
            TRD_BIZ[Trading Service<br/>+ GBM Generator]
            TRD_REPO[Trading Repository]
        end
        
        subgraph "market module"
            MKT_API[Market Handlers]
            MKT_BIZ[Market Service]
            MKT_REPO[Market Repository]
        end
    end
    
    subgraph "Data Layer"
        DB[(PostgreSQL)]
    end
    
    Flutter -->|REST API| API
    API --> ACC_API
    API --> TRD_API
    API --> MKT_API
    
    ACC_API --> ACC_BIZ
    ACC_BIZ --> ACC_REPO
    
    TRD_API --> TRD_BIZ
    TRD_BIZ --> TRD_REPO
    TRD_BIZ -.->|Balance Check| ACC_BIZ
    TRD_BIZ -.->|Instrument Lookup| MKT_BIZ
    
    MKT_API --> MKT_BIZ
    MKT_BIZ --> MKT_REPO
    
    ACC_REPO --> DB
    TRD_REPO --> DB
    MKT_REPO --> DB
```

## 2.4 Module Communication

| Communication Type | Pattern | Use Case |
|-------------------|---------|----------|
| Frontend ↔ Backend | REST API (HTTP) | All user interactions |
| Module ↔ Module | Direct function calls | Internal business logic |
| Module ↔ Database | Repository pattern | Data persistence |

---

# 3. SERVICE DEFINITIONS

## 3.1 Accounts Module

**Service ID**: SVC-AC-K3M  
**Service Name**: `accounts`  

### Purpose
Manages trading accounts and all financial operations including balance tracking, deposits, withdrawals, and transaction audit trail. This module is the single source of truth for all account-related data.

### Domain Alignment
- **Bounded Context**: Accounts Domain (DOM-AC-K3M)
- **Entities Owned**: Account (ENT-AC-K3M), Transaction (ENT-AC-T7R)

### Business Capabilities
- Account creation with SW-prefixed identifiers
- Balance queries and real-time updates
- Deposit operations with idempotency
- Withdrawal operations with balance validation
- Transaction recording for complete audit trail

### Data Domains
| Entity | Description | Storage |
|--------|-------------|---------|
| Account | Trading account with balance | `accounts` table |
| Transaction | Immutable financial records | `transactions` table |

### Public API
Endpoints exposed to external clients (Flutter app):

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/v1/accounts` | Create new trading account |
| GET | `/v1/accounts/{account_id}` | Get account details with balance |
| POST | `/v1/accounts/{account_id}/deposit` | Deposit funds (idempotent) |
| POST | `/v1/accounts/{account_id}/withdraw` | Withdraw funds (idempotent) |

### Internal API
Services offered to other modules (direct function calls):

| Function | Consumer | Purpose |
|----------|----------|---------|
| `GetBalance(accountID)` | trading | Validate funds before proposal/trade |
| `DebitAccount(accountID, amount, refID)` | trading | Deduct stake for trade |
| `CreditAccount(accountID, amount, refID)` | trading | Credit payout for winning trade |
| `RecordZeroPayout(accountID, refID)` | trading | Record $0 payout for losing trade |

### Dependencies
None (foundational module)

### Key Responsibilities
1. Generate unique account IDs with SW prefix
2. Maintain accurate balance with atomic updates
3. Enforce non-negative balance constraint
4. Process deposits with idempotency key validation
5. Process withdrawals with sufficient balance check
6. Create immutable transaction records for all balance changes
7. Support both STAKE/PAYOUT transactions (trading) and DEPOSIT/WITHDRAW (admin)

### User Stories Coverage
| Story ID | Summary |
|----------|---------|
| US-AC-T1A | View current account balance |
| US-AC-T2B | Balance updates after trade result |
| US-AC-A1A | Create new trading account |
| US-AC-A2B | Unique ID with SW prefix |
| US-AC-A3C | Set account currency at creation |
| US-AC-A4D | Optional external_id for broker |
| US-AC-A5E | Query account balance |
| US-AC-A6F | Deposit funds to account |
| US-AC-A7G | Withdraw funds from account |
| US-AC-A8H | Reject withdrawal if insufficient balance |
| US-AC-A9I | Deposit idempotency |
| US-AC-A10J | Withdraw idempotency |
| US-AC-A11K | Create transaction record |
| US-AC-A12L | Response with balance and transaction ID |
| US-AC-A13M | STAKE and PAYOUT transactions for trades |
| US-AC-A14N | Immutable transaction records |
| US-XU-F1A | Deposit immediately available |
| US-XU-F2B | Real-time balance consistency |

### Constraints
- All balance operations must be atomic (SERIALIZABLE isolation)
- Idempotency keys must be unique per operation type
- Transaction records are append-only (no updates/deletes)
- Balance must never go negative

### Requirements from Other Services
None

### Internal Structure
The module will be organized into logical components appropriate for a Score 5 application:
- **Handlers**: HTTP request handling and validation (`handlers/`)
- **Service**: Business logic for account operations (`service/`)
- **Repository**: Database operations with PostgreSQL (`repository/`)
- **Models**: Domain entities and DTOs (`models/`)

### Orchestration Requirements
- **Startup Dependencies**: PostgreSQL database
- **Health Check**: `/health` endpoint
- **Environment Variables**: `DATABASE_URL`, `PORT`
- **Database Requirements**: PostgreSQL 15+, `accounts` and `transactions` tables
- **Port Allocation**: Part of main application (default: 8080)

---

## 3.2 Trading Module

**Service ID**: SVC-TR-L8K  
**Service Name**: `trading`  

### Purpose
Manages the complete trade lifecycle from proposal generation through execution and portfolio management. This module owns the GBM price series generation algorithm and handles all trading business logic.

### Domain Alignment
- **Bounded Context**: Trading Domain (DOM-TR-L8K)
- **Entities Owned**: Proposal (ENT-TR-L8K), Contract (ENT-TR-M9J)

### Business Capabilities
- Generate 20-candle snapshots using GBM algorithm
- Create and manage proposals with 5-minute TTL
- Execute trades with atomic result evaluation
- Generate 20-candle continuations for trade resolution
- Store complete 40-candle series for audit
- Portfolio queries with filtering and pagination
- Account summary statistics calculation

### Data Domains
| Entity | Description | Storage |
|--------|-------------|---------|
| Proposal | Transient trade offers | `proposals` table |
| Contract | Executed trades with results | `contracts` table |

### Public API
Endpoints exposed to external clients (Flutter app):

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/v1/accounts/{account_id}/proposals` | Create new trade proposal |
| POST | `/v1/proposals/{proposal_id}/execute` | Execute trade with direction |
| GET | `/v1/accounts/{account_id}/contracts` | List contracts with filters |
| GET | `/v1/accounts/{account_id}/summary` | Account trading statistics |
| GET | `/v1/contracts/{contract_id}` | Get single contract details |

### Internal API
None (no other modules depend on trading)

### Dependencies
| Module | Purpose | Pattern |
|--------|---------|---------|
| accounts | Balance validation & updates | Direct function call |
| market | Instrument parameters for GBM | Direct function call |

### Key Responsibilities
1. Generate GBM price series with correct volatility parameters
2. Create proposals with 20-candle snapshots
3. Enforce one-active-proposal-per-account rule
4. Invalidate proposals when settings change
5. Handle proposal expiration (5-minute TTL)
6. Execute trades atomically:
   - Validate proposal validity
   - Generate continuation candles
   - Evaluate win/loss based on direction
   - Coordinate with accounts for balance updates
7. Store complete 40-candle series in contracts
8. Provide portfolio queries with pagination and filtering
9. Calculate all-time account statistics

### User Stories Coverage
| Story ID | Summary |
|----------|---------|
| US-TR-T3C | View 20-candle chart snapshot |
| US-TR-T4D | See potential payout before trade |
| US-TR-T5E | Proposal valid for 5 minutes |
| US-TR-T6F | New proposal on settings change |
| US-TR-T7G | Swipe UP for rise prediction |
| US-TR-T8H | Swipe DOWN for fall prediction |
| US-TR-T9I | Instant trade execution |
| US-TR-T10J | Watch continuation candles animate |
| US-TR-T11K | Entry/exit markers on chart |
| US-TR-T12L | Clear WIN/LOSS result |
| US-TR-T13M | Show profit amount on WIN |
| US-TR-T15O | Show loss amount on LOSS |
| US-TR-T16P | Swipe LEFT for new round |
| US-TR-T17Q | Auto-load fresh proposal |
| US-TR-T18R | View trade history |
| US-TR-T19S | Filter by date range |
| US-TR-T20T | Filter by market/series |
| US-TR-T21U | Filter by result |
| US-TR-T22V | All-time account statistics |
| US-TR-T23W | View full 40-candle series |
| US-TR-T45S | Notify on proposal expiry |
| US-TR-T46T | Notify on insufficient balance |
| US-TR-T47U | Notify on invalid stake |
| US-XU-A1C | Admin access to contract history |
| US-XU-A2D | Complete 40-candle series stored |

### Constraints
- Trade execution must be atomic (SERIALIZABLE isolation)
- Proposal expiration: exactly 5 minutes
- Stake range: $1.00 - $1,000.00
- Candle storage: JSONB format, 40 candles per contract
- Win condition: strictly greater/less (tie = loss)
- Payout formula: stake / 0.53

### Requirements from Other Services

**From accounts module:**
| Capability | Purpose | Priority |
|------------|---------|----------|
| `GetBalance(accountID)` | Validate sufficient funds | Critical |
| `DebitAccount(accountID, amount, refID)` | Deduct stake | Critical |
| `CreditAccount(accountID, amount, refID)` | Credit winnings | Critical |
| `RecordZeroPayout(accountID, refID)` | Record loss | Critical |

**From market module:**
| Capability | Purpose | Priority |
|------------|---------|----------|
| `GetInstrument(symbol)` | Get volatility parameters | Critical |
| `IsInstrumentActive(symbol)` | Validate tradeable | Critical |

### Internal Structure
The module will be organized into logical components appropriate for a Score 5 application:
- **Handlers**: HTTP request handling and validation (`handlers/`)
- **Service**: Trade lifecycle and business logic (`service/`)
- **GBM**: Price series generation algorithm (`gbm/`)
- **Repository**: Database operations for proposals/contracts (`repository/`)
- **Models**: Domain entities and DTOs (`models/`)

### Orchestration Requirements
- **Startup Dependencies**: PostgreSQL database, accounts module ready
- **Health Check**: `/health` endpoint
- **Environment Variables**: `DATABASE_URL`, `PORT`
- **Database Requirements**: PostgreSQL 15+, `proposals` and `contracts` tables
- **Port Allocation**: Part of main application (default: 8080)

---

## 3.3 Market Module

**Service ID**: SVC-MK-Q2M  
**Service Name**: `market`  

### Purpose
Provides reference data for tradeable instruments including volatility parameters used for GBM price generation. This module manages the four volatility series definitions and their trading availability.

### Domain Alignment
- **Bounded Context**: Market Domain (DOM-MK-Q2M)
- **Entities Owned**: Instrument (ENT-MK-Q2M)

### Business Capabilities
- List all available volatility instruments
- Provide volatility parameters for GBM generation
- Manage instrument active/inactive status

### Data Domains
| Entity | Description | Storage |
|--------|-------------|---------|
| Instrument | Volatility series definitions | `instruments` table (seeded) |

### Public API
Endpoints exposed to external clients (Flutter app):

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/v1/instruments` | List all instruments |
| GET | `/v1/instruments/{symbol}` | Get instrument details |

### Internal API
Services offered to other modules (direct function calls):

| Function | Consumer | Purpose |
|----------|----------|---------|
| `GetInstrument(symbol)` | trading | Volatility params for GBM |
| `IsInstrumentActive(symbol)` | trading | Validate instrument tradeable |
| `ListActiveInstruments()` | trading | Get available symbols |

### Dependencies
None (foundational module with reference data)

### Key Responsibilities
1. Seed instrument data at application startup
2. Provide instrument listing for UI
3. Supply volatility parameters to trading module
4. Manage instrument availability (active/inactive)
5. Maintain reference data integrity

### User Stories Coverage
| Story ID | Summary |
|----------|---------|
| US-UI-T28B | View available instruments |
| US-UI-T29C | Select from Vol50/100/200/300 |
| US-UI-T30D | Default to Vol100 |

### Constraints
- Instruments are reference data (no user CRUD)
- Four predefined series: Vol50, Vol100, Vol200, Vol300
- Parameters per PRD Appendix B:
  - Vol50: initial=10000, volatility=0.50
  - Vol100: initial=50000, volatility=1.00
  - Vol200: initial=100000, volatility=2.00
  - Vol300: initial=200000, volatility=3.00
- Interest rate and quanto drift = 0 for all

### Requirements from Other Services
None

### Internal Structure
The module will have a simple structure given its limited scope:
- **Handlers**: HTTP request handling (`handlers/`)
- **Service**: Instrument lookup logic (`service/`)
- **Repository**: Database queries for instruments (`repository/`)
- **Seed**: Initial data seeding (`seed/`)

### Orchestration Requirements
- **Startup Dependencies**: PostgreSQL database
- **Health Check**: `/health` endpoint
- **Environment Variables**: `DATABASE_URL`, `PORT`
- **Database Requirements**: PostgreSQL 15+, `instruments` table with seed data
- **Port Allocation**: Part of main application (default: 8080)

---

## 3.4 Frontend Application

**Service ID**: SVC-UI-A1B  
**Service Name**: `frontend`  

### Purpose
Flutter-based mobile application providing the arcade-style trading game interface with swipe gestures, candlestick chart rendering, animations, and local settings management.

### Domain Alignment
- **Layer**: Presentation/UI
- **Consumes**: All backend modules via REST API

### Business Capabilities
- Full-screen candlestick chart rendering
- Swipe gesture detection (UP/DOWN/LEFT/RIGHT)
- Trade result animations (50ms/candle)
- Win/loss overlays with particle effects
- Settings sheet (stake, market, theme, sound, haptics)
- Mobile-only and portrait-only enforcement
- Game over screen
- Local settings persistence

### Data Domains
| Data | Description | Storage |
|------|-------------|---------|
| Settings | User preferences | Local storage |
| Current Proposal | Active trade offer | In-memory state |
| Chart Data | OHLC candles | In-memory state |

### Public API
N/A (client application)

### Internal API
N/A (client application)

### Dependencies
| Module | Purpose | Pattern |
|--------|---------|---------|
| accounts | Balance display, game over detection | REST API |
| trading | Proposals, trade execution, portfolio | REST API |
| market | Instrument listing for settings | REST API |

### Key Responsibilities
1. Render candlestick charts using CustomPainter
2. Detect swipe gestures (UP=rise, DOWN=fall, LEFT=continue, RIGHT=settings)
3. Animate continuation candles at 50ms interval
4. Display win/loss overlays with appropriate styling
5. Generate celebration particles on wins (15 particles)
6. Manage settings sheet UI
7. Enforce stake limits ($1-$1000)
8. Provide instrument selection dropdown
9. Manage theme, sound, and haptic toggles
10. Detect and enforce mobile-only, portrait-only restrictions
11. Show game over screen when balance < $1
12. Persist settings locally
13. Auto-fetch new proposals when settings change or after trades

### User Stories Coverage
| Story ID | Summary |
|----------|---------|
| US-TR-T14N | Celebration particles on WIN |
| US-UI-T24X | Swipe RIGHT for settings |
| US-UI-T25Y | Stake slider adjustment |
| US-UI-T26Z | Stake limits $1-$1000 |
| US-UI-T27A | Default stake $10 |
| US-UI-T31E | Theme toggle (Light/Dark/System) |
| US-UI-T32F | Sound toggle |
| US-UI-T33G | Sound default ON |
| US-UI-T34H | Haptic toggle |
| US-UI-T35I | Haptic default ON |
| US-UI-T36J | Settings persist locally |
| US-UI-T37K | Full-screen candlestick chart |
| US-UI-T38L | Green bullish candles |
| US-UI-T39M | Red bearish candles |
| US-UI-T40N | 50ms per candle animation |
| US-UI-T41O | Rotate device reminder |
| US-UI-T42P | Mobile only screen |
| US-UI-T43Q | Game over screen |
| US-UI-T44R | Final balance on game over |

### Constraints
- Mobile-only: width ≤ 480px
- Portrait-only: orientation lock
- Swipe response: < 100ms
- Chart animation: 50ms/candle, no dropped frames
- Initial load: < 3 seconds
- Memory usage: < 100MB

### Requirements from Other Services

**From accounts module (via API):**
| Endpoint | Purpose | Priority |
|----------|---------|----------|
| GET `/v1/accounts/{id}` | Display balance | Critical |

**From trading module (via API):**
| Endpoint | Purpose | Priority |
|----------|---------|----------|
| POST `/v1/accounts/{id}/proposals` | Get chart snapshot | Critical |
| POST `/v1/proposals/{id}/execute` | Execute trade | Critical |
| GET `/v1/accounts/{id}/contracts` | Portfolio view | Medium |
| GET `/v1/accounts/{id}/summary` | Statistics | Medium |

**From market module (via API):**
| Endpoint | Purpose | Priority |
|----------|---------|----------|
| GET `/v1/instruments` | Settings dropdown | Medium |

### Internal Structure
Flutter application with Riverpod state management:
- **lib/screens/**: Game screen, game over screen
- **lib/widgets/**: Chart, settings sheet, result overlay, particles
- **lib/providers/**: State management (account, trading, settings)
- **lib/services/**: API client, local storage
- **lib/models/**: Data models (Account, Proposal, Contract, Instrument)
- **lib/utils/**: GBM visualization, gesture detection

### Orchestration Requirements
- **Startup Dependencies**: Backend API available
- **Health Check**: N/A (client application)
- **Environment Variables**: `API_BASE_URL`
- **Database Requirements**: None (uses local storage for settings)
- **Port Allocation**: N/A (mobile app)

---

# 4. DATA STRATEGY

## 4.1 Data Ownership

Each module owns its entities exclusively. Cross-module data access is only through published APIs or internal function calls.

| Module | Owned Entities | Access Pattern |
|--------|----------------|----------------|
| accounts | Account, Transaction | Repository only |
| trading | Proposal, Contract | Repository only |
| market | Instrument | Repository only (read-heavy) |

## 4.2 Database Schema

Single PostgreSQL database with logical table separation:

```
swipe_game_db
├── accounts          # Account records
├── transactions      # Immutable transaction log
├── proposals         # Temporary trade offers
├── contracts         # Executed trades
└── instruments       # Reference data (seeded)
```

## 4.3 Data Integrity Patterns

### Transaction Boundaries
All financial operations use SERIALIZABLE isolation:

1. **Trade Execution** (most critical):
   - Single atomic transaction
   - Validates proposal, creates contract, updates balance
   - Creates both STAKE and PAYOUT/ZERO transactions
   - Deletes consumed proposal

2. **Deposit/Withdraw**:
   - Idempotency key prevents duplicates
   - Atomic balance update + transaction record

3. **Proposal Creation**:
   - Deletes existing proposal for account
   - Validates balance >= stake
   - Creates new proposal atomically

### Consistency Model

| Operation | Isolation Level | Reason |
|-----------|-----------------|--------|
| Trade execution | SERIALIZABLE | Prevents double-spend, ensures atomicity |
| Deposit/Withdraw | SERIALIZABLE | Idempotency enforcement |
| Proposal creation | READ COMMITTED | Non-critical path |
| Read operations | READ COMMITTED | Standard reads |

## 4.4 Data Replication & Caching

For V1, no replication or caching is required:
- Single database instance
- Direct queries for all reads
- No read replicas
- No distributed caching

Future considerations:
- Redis cache for instrument lookups
- Read replica for portfolio queries

## 4.5 Audit Trail

The Transaction entity serves as the complete audit trail:
- Every balance change creates a Transaction
- Transactions are immutable (append-only)
- Reference ID links to source (contract ID or idempotency key)
- `balance_after` provides point-in-time balance

---

# 5. INTER-SERVICE COMMUNICATION MATRIX

| Consumer | Provider | Required Capabilities | Pattern | Purpose | Priority |
|----------|----------|----------------------|---------|---------|----------|
| trading | accounts | `GetBalance(accountID)` | Direct call | Check funds before proposal | Critical |
| trading | accounts | `DebitAccount(accountID, amount, refID)` | Direct call | Deduct stake for trade | Critical |
| trading | accounts | `CreditAccount(accountID, amount, refID)` | Direct call | Credit payout on win | Critical |
| trading | accounts | `RecordZeroPayout(accountID, refID)` | Direct call | Record loss transaction | Critical |
| trading | market | `GetInstrument(symbol)` | Direct call | GBM parameters | Critical |
| trading | market | `IsInstrumentActive(symbol)` | Direct call | Validate tradeable | Critical |
| frontend | accounts | GET `/v1/accounts/{id}` | REST API | Display balance | Critical |
| frontend | trading | POST `/v1/accounts/{id}/proposals` | REST API | Get chart snapshot | Critical |
| frontend | trading | POST `/v1/proposals/{id}/execute` | REST API | Execute trade | Critical |
| frontend | trading | GET `/v1/accounts/{id}/contracts` | REST API | Portfolio view | Medium |
| frontend | trading | GET `/v1/accounts/{id}/summary` | REST API | Statistics | Medium |
| frontend | market | GET `/v1/instruments` | REST API | Settings dropdown | Medium |

---

# 6. REQUIREMENTS COVERAGE MATRIX

| PRD Feature | Feature ID | Primary Module | Supporting Modules | Implementation Notes |
|-------------|------------|----------------|-------------------|---------------------|
| Account Management | FEA-AC-K3M | accounts | - | SW-prefixed IDs, currency, balance |
| Deposit/Withdraw Operations | FEA-AC-P7R | accounts | - | Idempotent, transaction records |
| Trade Proposal Generation | FEA-TR-L8K | trading | accounts, market | GBM, 20 candles, validation |
| Trade Execution | FEA-TR-M9J | trading | accounts | Atomic, continuation, result eval |
| Portfolio Management | FEA-TR-T5N | trading | accounts | Filters, pagination, statistics |
| Instrument Listing | FEA-MK-Q2M | market | - | 4 volatility series, reference data |
| Game Screen UI | FEA-UI-A1B | frontend | trading, accounts | Chart, gestures, balance |
| Result Overlay | FEA-UI-X9Z | frontend | trading | Animations, particles, overlay |
| Settings Sheet | FEA-UI-V3C | frontend | market | Stake, series, preferences |
| Mobile Restrictions | FEA-UI-D4E | frontend | - | Mobile-only, portrait-only |
| Game Over Screen | FEA-UI-F5G | frontend | accounts | Balance < $1 detection |

---

# 7. USER STORY COVERAGE MATRIX

| Story ID | Summary | Primary Module | Supporting Modules | API Exposure |
|----------|---------|----------------|-------------------|--------------|
| US-AC-T1A | View current balance | accounts | - | Public |
| US-AC-T2B | Balance updates after trade | accounts | trading | Public |
| US-AC-A1A | Create trading account | accounts | - | Public |
| US-AC-A2B | Unique SW-prefixed ID | accounts | - | Public |
| US-AC-A3C | Set currency at creation | accounts | - | Public |
| US-AC-A4D | Optional external_id | accounts | - | Public |
| US-AC-A5E | Query account balance | accounts | - | Public |
| US-AC-A6F | Deposit funds | accounts | - | Public |
| US-AC-A7G | Withdraw funds | accounts | - | Public |
| US-AC-A8H | Reject insufficient withdrawal | accounts | - | Public |
| US-AC-A9I | Deposit idempotency | accounts | - | Public |
| US-AC-A10J | Withdraw idempotency | accounts | - | Public |
| US-AC-A11K | Transaction records | accounts | - | Internal |
| US-AC-A12L | Response with balance/tx ID | accounts | - | Public |
| US-AC-A13M | STAKE/PAYOUT transactions | accounts | trading | Internal |
| US-AC-A14N | Immutable transactions | accounts | - | Internal |
| US-TR-T3C | View 20-candle snapshot | trading | market | Public |
| US-TR-T4D | See potential payout | trading | - | Public |
| US-TR-T5E | 5-minute proposal validity | trading | - | Internal |
| US-TR-T6F | New proposal on settings change | trading | - | Public |
| US-TR-T7G | Swipe UP for rise | trading | frontend | Public |
| US-TR-T8H | Swipe DOWN for fall | trading | frontend | Public |
| US-TR-T9I | Instant execution | trading | accounts | Public |
| US-TR-T10J | Animate continuation candles | trading | frontend | Public |
| US-TR-T11K | Entry/exit markers | trading | frontend | Public |
| US-TR-T12L | WIN/LOSS result | trading | accounts | Public |
| US-TR-T13M | Profit amount on WIN | trading | - | Public |
| US-TR-T14N | Celebration particles | frontend | - | N/A |
| US-TR-T15O | Loss amount on LOSS | trading | - | Public |
| US-TR-T16P | Swipe LEFT for new round | frontend | trading | N/A |
| US-TR-T17Q | Auto-load fresh proposal | frontend | trading | N/A |
| US-TR-T18R | View trade history | trading | - | Public |
| US-TR-T19S | Filter by date range | trading | - | Public |
| US-TR-T20T | Filter by market/series | trading | - | Public |
| US-TR-T21U | Filter by result | trading | - | Public |
| US-TR-T22V | All-time statistics | trading | - | Public |
| US-TR-T23W | View full 40-candle series | trading | - | Public |
| US-TR-T45S | Notify proposal expiry | trading | frontend | Public |
| US-TR-T46T | Notify insufficient balance | trading | accounts | Public |
| US-TR-T47U | Notify invalid stake | trading | - | Public |
| US-UI-T24X | Swipe RIGHT for settings | frontend | - | N/A |
| US-UI-T25Y | Stake slider | frontend | - | N/A |
| US-UI-T26Z | Stake limits $1-$1000 | frontend | trading | N/A |
| US-UI-T27A | Default stake $10 | frontend | - | N/A |
| US-UI-T28B | View instruments | market | - | Public |
| US-UI-T29C | Select Vol50/100/200/300 | market | frontend | Public |
| US-UI-T30D | Default Vol100 | frontend | - | N/A |
| US-UI-T31E | Theme toggle | frontend | - | N/A |
| US-UI-T32F | Sound toggle | frontend | - | N/A |
| US-UI-T33G | Sound default ON | frontend | - | N/A |
| US-UI-T34H | Haptic toggle | frontend | - | N/A |
| US-UI-T35I | Haptic default ON | frontend | - | N/A |
| US-UI-T36J | Settings persistence | frontend | - | N/A |
| US-UI-T37K | Full-screen chart | frontend | - | N/A |
| US-UI-T38L | Green bullish candles | frontend | - | N/A |
| US-UI-T39M | Red bearish candles | frontend | - | N/A |
| US-UI-T40N | 50ms animation | frontend | - | N/A |
| US-UI-T41O | Rotate reminder | frontend | - | N/A |
| US-UI-T42P | Mobile only screen | frontend | - | N/A |
| US-UI-T43Q | Game over screen | frontend | accounts | N/A |
| US-UI-T44R | Final balance | frontend | accounts | N/A |
| US-XU-F1A | Deposit immediately available | accounts | - | Public |
| US-XU-F2B | Real-time balance consistency | accounts | trading | Public |
| US-XU-A1C | Admin contract access | trading | - | Public |
| US-XU-A2D | 40-candle series stored | trading | - | Public |

---

# 8. DEVELOPMENT ORDER RECOMMENDATION

Based on module dependencies and business priorities:

## Phase 1: Foundation (Week 1)
1. **accounts** - No dependencies, foundational for all trading
   - Account CRUD, balance management
   - Deposit/withdraw with idempotency
   - Transaction recording

2. **market** - No dependencies, reference data provider
   - Instrument seeding
   - Instrument listing API

## Phase 2: Core Trading (Week 2)
3. **trading** - Depends on accounts, market
   - GBM generation algorithm
   - Proposal creation and lifecycle
   - Trade execution with result evaluation
   - Contract storage

## Phase 3: Portfolio & API (Week 3)
4. **trading** (continued)
   - Portfolio queries with filters
   - Account statistics
   - Full API completion

## Phase 4: Frontend (Weeks 3-4)
5. **frontend** - Depends on all backend modules
   - Game screen with chart
   - Gesture detection
   - Trade flow integration
   - Settings sheet
   - Result animations
   - Mobile/portrait restrictions
   - Polish and testing

---

# GLOSSARY

| Term | Definition |
|------|------------|
| Modular Monolith | Single deployable application with internally separated modules |
| GBM | Geometric Brownian Motion - algorithm for synthetic price generation |
| Module | Logical grouping of related functionality within the monolith |
| Proposal | Transient trade offer with 20-candle snapshot |
| Contract | Executed trade with complete 40-candle series |
| SERIALIZABLE | Highest database isolation level for critical transactions |
| Idempotency | Property ensuring repeated requests have same effect as single request |

---

# CHANGELOG

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2026-01-19 | Archi | Initial architecture creation |
