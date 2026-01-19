# Domain Modeling Preferences

## Overview
This document tracks all user directives, decisions, and clarifications that affect domain modeling for the Swipe Game platform.
**Important**: This document represents the CURRENT desired state, not a history of changes.

## Mode History
- 2026-01-19: New Mode - Initial domain model creation from PRD analysis

## User Input Log

### Entry 1: Initial Domain Input Checkpoint
**Type**: Question/Answer
**Question**: Before proceeding with domain modeling questions, is there anything specific about the data architecture, entity relationships, or domain boundaries you'd like to mention?
**Final User Decision**: No additional input - proceed with domain modeling questions
**Context**: User input checkpoint before detailed modeling
**Impact**: Proceeded with standard domain modeling approach
**Date**: 2026-01-19

### Entry 2: Transaction Tracking for Lost Trades
**Type**: Question/Answer
**Question**: For ZERO transactions (recorded when a trade is lost), should these be stored as actual Transaction records, not stored at all, or stored as PAYOUT with $0?
**Final User Decision**: Store ZERO as actual Transaction records for complete audit trail
**Context**: Clarifying audit trail completeness requirements
**Impact**: Every trade generates exactly 2 transactions: STAKE (debit) + PAYOUT/ZERO (credit/record)
**Date**: 2026-01-19

### Entry 3: Proposal-Contract Relationship
**Type**: Question/Answer
**Question**: When a Proposal is executed and becomes a Contract, should the model treat this as Conversion, Reference, or Embedded?
**Final User Decision**: Conversion - Proposals are transient, deleted when Contract is created
**Context**: Determining lifecycle relationship between Proposal and Contract entities
**Impact**: Proposal table only holds pending proposals; no historical proposal records
**Date**: 2026-01-19

### Entry 4: Instrument Data Storage
**Type**: Question/Answer
**Question**: Should Instruments (volatility series) be seed data, code constants, or configurable database records?
**Final User Decision**: Seed data - stored in database, populated at deployment time
**Context**: Determining whether instrument parameters are stored in DB or code
**Impact**: Instrument entity created as reference data with seed script at deployment
**Date**: 2026-01-19

## Decision Categories

### Entity Boundaries
**Decision**: Five core entities identified: Account, Transaction, Proposal, Contract, Instrument
**Rationale**: Maps directly to PRD features and business concepts
**Alternatives Considered**: 
- Combining Proposal into Contract (rejected: different lifecycles)
- Separating Candle as entity (rejected: embedded as value object in JSONB)
**Trade-offs**: Simpler model with some denormalization (candles in JSONB)
**Related Entries**: Entry 3

### Domain Groupings
**Decision**: Three logical domains - Accounts (AC), Trading (TR), Market (MK)
**Rationale**: Groups entities by business capability and ownership
**Alternatives Considered**:
- Single monolithic domain (rejected: less clear ownership)
- Four domains separating Transactions (rejected: over-engineering)
**Trade-offs**: Clear boundaries vs. potential overhead; appropriate for monolith
**Related Entries**: Entry 1

### Data Ownership Strategy
**Decision**: Single source of truth per entity; cross-domain references by ID only
**Rationale**: Clear ownership enables consistent data access patterns
**Alternatives Considered**:
- Shared ownership (rejected: ambiguous responsibility)
- Full duplication (rejected: consistency challenges)
**Trade-offs**: Some joins required vs. data consistency
**Related Entries**: Entry 4

### Consistency Patterns
**Decision**: Strong consistency (SERIALIZABLE) for all financial operations; Read-committed for queries
**Rationale**: Financial accuracy is critical; cannot tolerate race conditions or double-spend
**Alternatives Considered**:
- Eventual consistency (rejected: inappropriate for financial operations)
- CQRS (deferred: not needed at V1 scale)
**Trade-offs**: Performance impact acceptable for correctness guarantees
**Related Entries**: Entry 2

## Step-Specific Sections

### Domain Boundaries
- **Separation Criteria**: Entities grouped by business capability (accounts vs. trading vs. market)
- **Boundary Definition**: Each domain owns specific entities with clear CRUD responsibilities
- **Special Cases**: 
  - Proposal is transient (deleted on conversion or expiration)
  - Contract is immutable (audit requirement)

### Data Ownership Strategy
- **Approach**: Centralized within monolithic application; logical domain separation only
- **Ownership Rules**: 
  - Accounts domain: Account, Transaction
  - Trading domain: Proposal, Contract
  - Market domain: Instrument
- **Shared Data Handling**: Cross-domain access via read-only queries (e.g., balance check)

### Consistency Patterns
- **Strong Consistency Required**:
  - Trade execution (proposal → contract conversion)
  - Deposit/withdraw operations
  - Balance updates
- **Eventual Consistency Acceptable**:
  - Instrument listing queries
- **Transaction Boundaries**:
  - Trade execution: single atomic transaction covering proposal validation, contract creation, balance updates
  - Deposit/withdraw: single atomic transaction with idempotency check

### Audit Trail Strategy
- **Complete Audit**: All financial operations recorded as immutable Transaction records
- **ZERO Transactions**: Explicitly recorded for lost trades (user decision Entry 2)
- **Contract Immutability**: Full 40-candle series stored for audit and replay
