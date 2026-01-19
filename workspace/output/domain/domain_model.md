# Domain Model - Swipe Game
## Mobile-First Arcade Trading Platform

**Version**: 1.0  
**Date**: 2026-01-19  
**Status**: Draft  

---

# 1. EXECUTIVE SUMMARY

This domain model defines the core business entities for the Swipe Game platform—a mobile-first arcade-style binary options trading game. The model captures five primary entities across three logical domains:

- **Accounts Domain**: Account and Transaction entities manage user trading accounts and all financial operations
- **Trading Domain**: Proposal (transient) and Contract entities handle the trade lifecycle
- **Market Domain**: Instrument entity defines the available volatility series

The model emphasizes strong consistency for financial operations, complete audit trails for all transactions, and clear ownership boundaries for data access control.

---

# 2. CORE BUSINESS ENTITIES

## 2.1 Account (ENT-AC-K3M)

**Description**: A trading account that holds funds and enables participation in the swipe game. Each account has a unique system-generated identifier and maintains a single-currency balance.

**Key Attributes**:
| Attribute | Description | Business Rules |
|-----------|-------------|----------------|
| Account ID | Unique identifier with 'SW' prefix | System-generated, immutable (e.g., SW1001) |
| Currency | Three-letter currency code | Uppercase, set at creation, immutable |
| Balance | Current available funds | Non-negative, updated atomically |
| External ID | Optional broker reference | For future integration, nullable |
| Created At | Account creation timestamp | System-generated, immutable |

**Business Identifier**: Account ID (SW-prefixed unique identifier)

**Lifecycle**:
- **Creation**: Administrator creates account with currency
- **Active**: Balance can be modified via transactions; can request proposals and execute trades
- **Game Over State**: When balance < $1.00 (minimum stake), trading is disabled but account persists

**Business Rules**:
- BR-AC-W2X: Balance must be ≥ stake for any trade operation
- BR-AC-Y3Z: Balance < $1.00 triggers game over state (cannot trade)
- Accounts cannot be deleted (soft-delete may be considered for future)

**PRD References**: FEA-AC-K3M (Account Management), FEA-AC-P7R (Deposit/Withdraw)

---

## 2.2 Transaction (ENT-AC-T7R)

**Description**: An immutable record of any financial operation affecting an account's balance. Provides complete audit trail for all fund movements.

**Key Attributes**:
| Attribute | Description | Business Rules |
|-----------|-------------|----------------|
| Transaction ID | Unique identifier (UUID) | System-generated, immutable |
| Account ID | Owning account reference | Required, immutable |
| Type | Operation type | DEPOSIT, WITHDRAW, STAKE, PAYOUT, ZERO |
| Amount | Transaction amount | Positive for credits, context-dependent |
| Balance After | Account balance post-transaction | Snapshot for audit |
| Reference ID | Related entity reference | Contract ID for STAKE/PAYOUT/ZERO; idempotency key for DEPOSIT/WITHDRAW |
| Created At | Transaction timestamp | System-generated, immutable |

**Business Identifier**: Transaction ID (UUID)

**Lifecycle**:
- **Creation**: Created atomically with balance update
- **Immutable**: Once created, cannot be modified or deleted

**Business Rules**:
- Transactions are append-only (no updates or deletes)
- DEPOSIT/WITHDRAW require idempotency key to prevent duplicates
- STAKE creates negative balance impact; PAYOUT creates positive impact
- ZERO records $0 payout for lost trades (complete audit trail)
- Every trade generates exactly 2 transactions: STAKE (debit) + PAYOUT/ZERO (credit/record)

**PRD References**: FEA-AC-P7R (Deposit/Withdraw), Appendix D (Transaction Types)

---

## 2.3 Proposal (ENT-TR-L8K)

**Description**: A transient trade offer containing a 20-candle market snapshot and calculated payout. Represents the "snapshot phase" of the game before user commits to a direction.

**Key Attributes**:
| Attribute | Description | Business Rules |
|-----------|-------------|----------------|
| Proposal ID | Unique identifier (UUID) | System-generated |
| Account ID | Requesting account | Required |
| Instrument Symbol | Selected volatility series | Must be active instrument |
| Stake | Wagered amount | $1.00 - $1,000.00, 2 decimal precision |
| Potential Payout | Calculated win amount | stake / 0.53 (3% commission) |
| Snapshot Candles | 20 OHLC candles (JSONB) | Generated via GBM algorithm |
| Reference Close | Close price of candle 20 | Entry point for trade evaluation |
| Expires At | Proposal expiration time | Created + 5 minutes (fixed TTL) |
| Created At | Proposal creation timestamp | System-generated |

**Business Identifier**: Proposal ID (UUID)

**Lifecycle**:
- **Creation**: Generated when user requests a trade snapshot
- **Active**: Valid for 5 minutes, can be executed once
- **Consumed**: Deleted when converted to Contract
- **Expired**: Deleted after TTL or when new proposal created for same account
- **Invalidated**: Deleted when user changes settings (stake or series)

**Business Rules**:
- BR-TR-Q9R: Proposals expire after 5 minutes
- BR-TR-S0T: Only one active proposal per account; new proposal invalidates previous
- BR-TR-U1V: Settings change invalidates current proposal
- BR-TR-A4B/C5D: Stake must be within $1.00 - $1,000.00 range
- Account balance must be ≥ stake at proposal creation

**PRD References**: FEA-TR-L8K (Trade Proposal Generation)

---

## 2.4 Contract (ENT-TR-M9J)

**Description**: An executed trade containing the complete 40-candle series (20 snapshot + 20 continuation) and the final result. This is the permanent record of a completed game round.

**Key Attributes**:
| Attribute | Description | Business Rules |
|-----------|-------------|----------------|
| Contract ID | Unique identifier (UUID) | System-generated, immutable |
| Account ID | Owning account | Required, immutable |
| Instrument Symbol | Traded volatility series | Captured from proposal |
| Direction | User's prediction | "up" (rise) or "down" (fall) |
| Stake | Amount wagered | Captured from proposal |
| Payout | Amount won (or $0) | Calculated based on result |
| Result | Trade outcome | "won" or "lost" |
| Entry Price | Reference close (candle 20) | From proposal |
| Exit Price | Final close (candle 40) | From continuation series |
| Full Candles | Complete 40 OHLC candles (JSONB) | Snapshot + Continuation |
| Executed At | Trade execution timestamp | System-generated, immutable |

**Business Identifier**: Contract ID (UUID)

**Lifecycle**:
- **Creation**: Created atomically when proposal is executed
- **Immutable**: Once created, cannot be modified or deleted

**Business Rules**:
- BR-TR-A1B: direction="up" AND exit > entry → result="won"
- BR-TR-C2D: direction="up" AND exit ≤ entry → result="lost"
- BR-TR-E3F: direction="down" AND exit < entry → result="won"
- BR-TR-G4H: direction="down" AND exit ≥ entry → result="lost"
- BR-TR-I5J: Tie (exit = entry) always results in "lost"
- BR-TR-K6L: Payout = stake / 0.53 ≈ 1.887x stake (if won)
- Full 40-candle series stored for audit and replay
- Contract ownership verified for access (only owning account can view)

**PRD References**: FEA-TR-M9J (Trade Execution), FEA-TR-T5N (Portfolio Management)

---

## 2.5 Instrument (ENT-MK-Q2M)

**Description**: A volatility index definition representing a synthetic market that can be traded. Instruments are reference data seeded at deployment.

**Key Attributes**:
| Attribute | Description | Business Rules |
|-----------|-------------|----------------|
| Symbol | Unique instrument code | Vol50, Vol100, Vol200, Vol300 |
| Name | Display name | Human-readable label |
| Description | Instrument explanation | For UI display |
| Volatility | Volatility factor | Decimal (0.50, 1.00, 2.00, 3.00) |
| Initial Value | Starting price for GBM | Series-specific (10000, 50000, 100000, 200000) |
| Precision | Price decimal precision | 0.001 for all series |
| Is Active | Trading availability flag | Controls whether instrument can be selected |

**Business Identifier**: Symbol (unique string)

**Lifecycle**:
- **Seed**: Created at deployment from seed data
- **Active**: Available for trading when is_active = true
- **Inactive**: Can be disabled but not deleted

**Business Rules**:
- Instruments are reference data (no user CRUD operations)
- Symbol must be unique
- Only active instruments can be selected for proposals
- Interest rate and quanto drift are zero for all V1 instruments (per PRD Appendix B)

**PRD References**: FEA-MK-Q2M (Instrument Listing), Appendix B (Volatility Series Parameters)

---

# 3. ENTITY RELATIONSHIPS

## 3.1 Relationship Diagram

```mermaid
erDiagram
    Account ||--o{ Transaction : "has"
    Account ||--o| Proposal : "has active"
    Account ||--o{ Contract : "owns"
    Instrument ||--o{ Proposal : "referenced by"
    Instrument ||--o{ Contract : "traded on"
    
    Account {
        string account_id PK
        string currency
        decimal balance
        string external_id
        timestamp created_at
    }
    
    Transaction {
        uuid transaction_id PK
        string account_id FK
        enum type
        decimal amount
        decimal balance_after
        string reference_id
        timestamp created_at
    }
    
    Proposal {
        uuid proposal_id PK
        string account_id FK
        string instrument_symbol FK
        decimal stake
        decimal potential_payout
        jsonb snapshot_candles
        decimal reference_close
        timestamp expires_at
        timestamp created_at
    }
    
    Contract {
        uuid contract_id PK
        string account_id FK
        string instrument_symbol FK
        enum direction
        decimal stake
        decimal payout
        enum result
        decimal entry_price
        decimal exit_price
        jsonb full_candles
        timestamp executed_at
    }
    
    Instrument {
        string symbol PK
        string name
        string description
        decimal volatility
        decimal initial_value
        decimal precision
        boolean is_active
    }
```

## 3.2 Relationship Catalog

### REL-AC-T7R: Account → Transaction
| Aspect | Description |
|--------|-------------|
| Participating Entities | Account (ENT-AC-K3M) → Transaction (ENT-AC-T7R) |
| Type | Composition (one-to-many) |
| Cardinality | One Account has zero or many Transactions |
| Business Rules | Transactions cannot exist without an Account; deleted accounts cascade delete transactions |
| Cascade Behavior | Delete: Cascade (if account deletion implemented) |
| Temporal Aspects | Transactions are time-ordered; balance_after provides point-in-time balance |

### REL-AC-P8K: Account → Proposal
| Aspect | Description |
|--------|-------------|
| Participating Entities | Account (ENT-AC-K3M) → Proposal (ENT-TR-L8K) |
| Type | Association (one-to-zero-or-one) |
| Cardinality | One Account has at most one active Proposal |
| Business Rules | Creating new proposal invalidates previous; expired proposals auto-cleaned |
| Cascade Behavior | Delete: Cascade (if account deletion implemented) |
| Temporal Aspects | Proposals have fixed 5-minute TTL |

### REL-AC-C9J: Account → Contract
| Aspect | Description |
|--------|-------------|
| Participating Entities | Account (ENT-AC-K3M) → Contract (ENT-TR-M9J) |
| Type | Composition (one-to-many) |
| Cardinality | One Account owns zero or many Contracts |
| Business Rules | Contract ownership verified for access control |
| Cascade Behavior | Delete: Cascade (if account deletion implemented) |
| Temporal Aspects | Contracts are immutable historical records |

### REL-MK-P2K: Instrument → Proposal
| Aspect | Description |
|--------|-------------|
| Participating Entities | Instrument (ENT-MK-Q2M) → Proposal (ENT-TR-L8K) |
| Type | Association (one-to-many) |
| Cardinality | One Instrument referenced by zero or many Proposals |
| Business Rules | Only active instruments can be selected for new proposals |
| Cascade Behavior | Restrict: Cannot deactivate instrument with active proposals |
| Temporal Aspects | Instrument symbol captured at proposal creation |

### REL-MK-C3M: Instrument → Contract
| Aspect | Description |
|--------|-------------|
| Participating Entities | Instrument (ENT-MK-Q2M) → Contract (ENT-TR-M9J) |
| Type | Association (one-to-many) |
| Cardinality | One Instrument traded in zero or many Contracts |
| Business Rules | Instrument symbol stored with contract for historical reference |
| Cascade Behavior | None: Historical contracts preserve instrument symbol |
| Temporal Aspects | Instrument parameters at trade time captured in contract |

### REL-TR-P2C: Proposal → Contract (Conversion)
| Aspect | Description |
|--------|-------------|
| Participating Entities | Proposal (ENT-TR-L8K) → Contract (ENT-TR-M9J) |
| Type | Conversion (one-to-one, transient) |
| Cardinality | One Proposal converts to exactly one Contract |
| Business Rules | Proposal consumed (deleted) when Contract created |
| Cascade Behavior | N/A: Proposal deleted on conversion |
| Temporal Aspects | Atomic transaction: proposal validation, contract creation, balance updates |

---

# 4. DOMAIN BOUNDARIES

## 4.1 Domain Mapping

```mermaid
graph TB
    subgraph "Accounts Domain (AC)"
        Account[Account<br/>ENT-AC-K3M]
        Transaction[Transaction<br/>ENT-AC-T7R]
    end
    
    subgraph "Trading Domain (TR)"
        Proposal[Proposal<br/>ENT-TR-L8K]
        Contract[Contract<br/>ENT-TR-M9J]
    end
    
    subgraph "Market Domain (MK)"
        Instrument[Instrument<br/>ENT-MK-Q2M]
    end
    
    Account --> Transaction
    Account -.-> Proposal
    Account --> Contract
    Instrument -.-> Proposal
    Instrument -.-> Contract
```

## 4.2 Bounded Contexts

### DOM-AC-K3M: Accounts Context
**Responsibility**: Manages user accounts and all financial transactions
**Entities Owned**: Account, Transaction
**Capabilities**:
- Account creation and management
- Balance queries and updates
- Deposit/withdraw operations
- Transaction history and audit trail

### DOM-TR-L8K: Trading Context
**Responsibility**: Manages the trade lifecycle from proposal to contract
**Entities Owned**: Proposal, Contract
**Capabilities**:
- Proposal generation with GBM series
- Trade execution and result evaluation
- Portfolio queries and filtering
- Candle series storage and retrieval

### DOM-MK-Q2M: Market Context
**Responsibility**: Provides reference data for tradeable instruments
**Entities Owned**: Instrument
**Capabilities**:
- Instrument listing
- Volatility parameters for GBM generation
- Active/inactive instrument management

## 4.3 Shared Concepts

| Concept | Used By | Ownership |
|---------|---------|-----------|
| Account ID | All domains | Accounts Domain |
| Instrument Symbol | Trading, Market | Market Domain |
| Currency | Accounts | Accounts Domain |
| Balance | Accounts, Trading (validation) | Accounts Domain |

## 4.4 Integration Points

| From | To | Purpose | Pattern |
|------|-----|---------|---------|
| Trading → Accounts | Balance validation | Verify funds before proposal/trade | Synchronous query |
| Trading → Accounts | Balance update | Debit stake, credit payout | Atomic transaction |
| Trading → Market | Instrument lookup | Get volatility params for GBM | Synchronous query |

---

# 5. DATA OWNERSHIP STRATEGY

## 5.1 Ownership Principles

1. **Single Source of Truth**: Each entity is owned by exactly one domain
2. **Reference by ID**: Cross-domain references use identifiers only
3. **Immutable References**: Once a contract captures an instrument symbol, it's self-contained
4. **Audit Completeness**: All state changes recorded as transactions

## 5.2 Domain Ownership Matrix

| Entity | Owning Domain | Read Access | Write Access |
|--------|---------------|-------------|--------------|
| Account | Accounts | Trading (balance check) | Accounts only |
| Transaction | Accounts | Accounts only | Accounts only |
| Proposal | Trading | Trading only | Trading only |
| Contract | Trading | Trading only | Trading only (create-only) |
| Instrument | Market | Trading, Market | Market only (seed data) |

## 5.3 Reference Data Strategy

**Instrument** is the only reference data entity:
- Seeded at deployment time
- Read by Trading domain for GBM generation
- Symbol captured in Proposal/Contract for historical reference
- Parameters (volatility, initial value) used at generation time, not stored in trade

---

# 6. CONSISTENCY PATTERNS

## 6.1 Transaction Boundaries

### Trade Execution (Strong Consistency Required)
```
BEGIN TRANSACTION
  1. Validate proposal exists and not expired
  2. Validate account balance >= stake
  3. Generate 20 continuation candles
  4. Evaluate result (win/loss)
  5. Create Contract record
  6. Create STAKE Transaction (debit)
  7. Create PAYOUT/ZERO Transaction (credit/record)
  8. Update Account balance
  9. Delete Proposal
COMMIT
```

### Deposit/Withdraw (Strong Consistency Required)
```
BEGIN TRANSACTION
  1. Check idempotency key not used
  2. Validate account exists
  3. For withdraw: validate balance >= amount
  4. Create Transaction record
  5. Update Account balance
COMMIT
```

### Proposal Creation (Strong Consistency Required)
```
BEGIN TRANSACTION
  1. Validate account exists and balance >= stake
  2. Validate instrument is active
  3. Delete any existing proposal for account
  4. Generate 20 snapshot candles via GBM
  5. Create Proposal record
COMMIT
```

## 6.2 Consistency Requirements

| Operation | Consistency Level | Reason |
|-----------|------------------|--------|
| Account balance update | Strong | Financial accuracy critical |
| Trade execution | Strong | Must be atomic (all-or-nothing) |
| Transaction creation | Strong | Audit trail integrity |
| Proposal creation | Strong | Balance validation required |
| Portfolio queries | Read-committed | Historical data, no writes |
| Instrument listing | Eventual OK | Reference data, rarely changes |

## 6.3 Isolation Levels

- **Trade Execution**: SERIALIZABLE (prevents double-spend, race conditions)
- **Deposit/Withdraw**: SERIALIZABLE (idempotency enforcement)
- **Proposal Creation**: READ COMMITTED (acceptable for non-critical path)
- **Read Operations**: READ COMMITTED (standard)

---

# 7. DATA ARCHITECTURE PRINCIPLES

## 7.1 Data Isolation

Since this is a monolithic application:
- All entities share a single PostgreSQL database
- Logical separation via table naming conventions (e.g., accounts, transactions, proposals, contracts, instruments)
- No cross-schema queries needed; joins within single database

## 7.2 Data Sharing Patterns

| Pattern | Usage |
|---------|-------|
| Direct Join | Account → Transaction (same domain) |
| Foreign Key | Contract → Account (cross-domain reference) |
| Embedded Data | Contract stores full candle series (denormalized for audit) |
| Lookup | Proposal/Contract → Instrument (reference by symbol) |

## 7.3 Event Sourcing Candidates

For V1, traditional CRUD with transaction logging is sufficient. Future considerations:
- **Transaction History**: Already append-only (natural event log)
- **Contract History**: Immutable by design

## 7.4 CQRS Opportunities

Current scale does not require CQRS. Future considerations:
- **Portfolio Queries**: Could benefit from read-optimized views with precomputed stats
- **Balance Queries**: Direct reads sufficient for V1 scale

---

# 8. VALUE OBJECTS

These concepts are embedded within entities rather than being standalone:

## 8.1 Candle (OHLC)
**Used In**: Proposal (snapshot_candles), Contract (full_candles)
**Structure**: `{ open, high, low, close }` (all decimal)
**Storage**: JSONB array

## 8.2 Money
**Used In**: Account (balance), Transaction (amount), Proposal (stake, payout), Contract (stake, payout)
**Precision**: 2 decimal places
**Constraints**: Non-negative for balances; amount constraints per operation

## 8.3 Direction
**Used In**: Contract
**Values**: "up" (rise), "down" (fall)
**Type**: Enumeration

## 8.4 TradeResult
**Used In**: Contract
**Values**: "won", "lost"
**Type**: Enumeration

## 8.5 TransactionType
**Used In**: Transaction
**Values**: DEPOSIT, WITHDRAW, STAKE, PAYOUT, ZERO
**Type**: Enumeration

---

# 9. GLOSSARY

## 9.1 Business Terms

| Term | Definition |
|------|------------|
| Swipe Game | The overall trading game platform |
| Rise Contract | A trade predicting price will go up |
| Fall Contract | A trade predicting price will go down |
| Snapshot Phase | Initial game phase showing 20 static candles |
| Result Phase | Animation of 20 continuation candles and outcome |
| GBM | Geometric Brownian Motion algorithm for price generation |
| Volatility Index | Synthetic trading instrument with defined volatility |

## 9.2 Entity Quick Reference

| Entity ID | Entity Name | Domain | Description |
|-----------|-------------|--------|-------------|
| ENT-AC-K3M | Account | Accounts | Trading account with balance |
| ENT-AC-T7R | Transaction | Accounts | Financial operation record |
| ENT-TR-L8K | Proposal | Trading | Pending trade offer (transient) |
| ENT-TR-M9J | Contract | Trading | Executed trade (permanent) |
| ENT-MK-Q2M | Instrument | Market | Volatility series definition |

## 9.3 Relationship Quick Reference

| Relationship ID | From → To | Type | Cardinality |
|-----------------|-----------|------|-------------|
| REL-AC-T7R | Account → Transaction | Composition | 1:N |
| REL-AC-P8K | Account → Proposal | Association | 1:0..1 |
| REL-AC-C9J | Account → Contract | Composition | 1:N |
| REL-MK-P2K | Instrument → Proposal | Association | 1:N |
| REL-MK-C3M | Instrument → Contract | Association | 1:N |
| REL-TR-P2C | Proposal → Contract | Conversion | 1:1 |

---

# CHANGELOG

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2026-01-19 | Archi | Initial domain model creation |
