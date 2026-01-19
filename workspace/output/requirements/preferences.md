# Requirements Preferences

## Overview
This document tracks all user directives, decisions, and clarifications that affect the requirements phase.
**Important**: This document represents the CURRENT desired state, not a history of changes.

## Mode History
- 2026-01-19: New Mode - Initial PRD creation for Swipe Game

---

## Complexity Assessment

### Assessment Results
| Dimension | Score | Justification |
|-----------|-------|---------------|
| Technical Complexity | 2/3 | Multiple components (9 API endpoints, GBM algorithm, atomic transactions, proposal management, Flutter app with gestures/animations). Not microservices but distributed logic. |
| User Complexity | 1/2 | Single user type (trader) with account-based access. No auth in V1, but financial account management with ownership verification. |
| Integration Complexity | 0/2 | Explicitly standalone - "Platform does NOT depend on external services". |
| Regulatory/Compliance | 1/2 | Financial transactions require audit trails. Synthetic indices and "No PII" reduce regulatory burden. |
| Scale/Performance | 1/1 | Performance-critical: <100ms swipe response, 50ms/candle animation, <3s initial load. |

**Total Score**: 5/10

### Template Selection
**Selected Template**: Standard PRD Template (`templates/prd_standard.md`)
**Rationale**: Score of 5 falls within 4-7 range for Standard template. The application is a business application with moderate complexity - not a simple utility (0-3) nor a heavily regulated complex system (8-10).
**User Override**: None

---

## User Input Log

### Entry 1: Initial Clarifications Batch
**Type**: Question/Answer
**Question**: Presented 6 clarification questions covering database provider, broker integration, funds flow, proposal TTL, candle timeframe, and portfolio summary scope.
**Final User Decision**: 
1. Use self-managed PostgreSQL (not Supabase)
2. Broker integration is future scope, not V1
3. Funds are admin-deposited for V1
4. Fixed 5-minute TTL for proposals
5. Candles are synthetic (no real timeframe)
6. Portfolio summary shows all-time account stats
**Context**: Initial analysis identified ambiguities between product brief and workspace preferences
**Impact**: Directly affected technology choices and V1 scope decisions in PRD
**Date**: 2026-01-19

---

## Decision Categories

### Scope Decisions

#### V1 Feature Scope
**Decision**: Focus on core trading game functionality without user authentication or self-service deposit/withdraw
**Rationale**: Brief explicitly states "Authentication: Phase 2 (not in V1)"
**Alternatives Considered**: Including basic auth from start
**Trade-offs**: Simpler V1 but requires account_id management; admin deposits funds manually
**Related Entries**: Entry 1

#### Broker Integration
**Decision**: Support `external_id` field but broker integration is future scope
**Rationale**: User clarification that this is not V1 scope
**Alternatives Considered**: Removing external_id entirely; implementing broker API
**Trade-offs**: Field exists for forward compatibility but no integration work in V1
**Related Entries**: Entry 1

### Technology Choices

#### Database Provider
**Decision**: Self-managed PostgreSQL on AWS
**Rationale**: User explicitly chose PostgreSQL over Supabase mentioned in brief; aligns with workspace preferences
**Alternatives Considered**: Supabase (brief original), other managed PostgreSQL services
**Trade-offs**: More infrastructure management but full control; aligns with workspace DevOps preferences (Docker, AWS)
**Related Entries**: Entry 1

#### Frontend Framework
**Decision**: Flutter with Riverpod state management
**Rationale**: Specified in product brief and aligns with workspace preferences
**Alternatives Considered**: None - explicitly specified
**Trade-offs**: Cross-platform support but requires Flutter expertise
**Related Entries**: N/A (from brief)

#### Backend Framework
**Decision**: Go with Gin framework
**Rationale**: Specified in workspace preferences
**Alternatives Considered**: None - workspace preference
**Trade-offs**: Fast and lightweight; strong typing
**Related Entries**: N/A (from workspace preferences)

### Business Rules

#### Proposal Expiration
**Decision**: Fixed 5-minute TTL (not configurable)
**Rationale**: User decision to simplify implementation
**Alternatives Considered**: Configurable TTL per environment or admin setting
**Trade-offs**: Simpler implementation but less flexibility
**Related Entries**: Entry 1

#### Candle Timeframe
**Decision**: Synthetic/abstract candles with no real-world time mapping
**Rationale**: User clarification - candles represent abstract game rounds, not real time periods
**Alternatives Considered**: 1-second candles, 1-minute candles
**Trade-offs**: Simpler GBM implementation; clearer that this is synthetic trading
**Related Entries**: Entry 1

#### Portfolio Summary Scope
**Decision**: Summary always shows all-time account statistics regardless of applied filters
**Rationale**: User decision for consistency
**Alternatives Considered**: Summary reflecting filtered results only
**Trade-offs**: Users always see lifetime performance; filter affects only trade list
**Related Entries**: Entry 1

#### Funds Flow
**Decision**: Admin-deposited funds only in V1; no self-service deposit/withdraw for traders
**Rationale**: User clarification - simplifies V1 scope
**Alternatives Considered**: Payment gateway integration, demo/test mode
**Trade-offs**: Requires admin intervention; simpler V1 but operational overhead
**Related Entries**: Entry 1

### Feature Priorities

#### P0 (Critical) Features
- Account Management (FEA-AC-K3M)
- Deposit/Withdraw Operations (FEA-AC-P7R)
- Trade Proposal Generation (FEA-TR-L8K)
- Trade Execution (FEA-TR-M9J)
- Game Screen UI (FEA-UI-A1B)
- Result Overlay (FEA-UI-X9Z)
- Mobile Restrictions (FEA-UI-D4E)

#### P1 (Important) Features
- Portfolio Management (FEA-TR-T5N)
- Instrument Listing (FEA-MK-Q2M)
- Settings Sheet (FEA-UI-V3C)
- Game Over Screen (FEA-UI-F5G)

#### P2 (Nice-to-have) Features
- None defined for V1

### Technical Constraints

#### Performance Targets
**Decision**: Stricter than workspace defaults for user-facing operations
- API: < 200ms p95 (matches workspace)
- Swipe Response: < 100ms (stricter than workspace 200ms - from brief)
- Chart Animation: 50ms per candle, no dropped frames
- Initial Load: < 3 seconds

**Rationale**: Gaming experience requires faster feedback than typical business apps
**Related Entries**: N/A (from brief)

#### Data Storage
**Decision**: Full 40-candle series stored for each trade
**Rationale**: Audit requirement from brief
**Alternatives Considered**: Storing only reference/exit prices
**Trade-offs**: More storage but complete audit trail
**Related Entries**: N/A (from brief)

---

## Notes

### Items Explicitly Out of Scope for V1
1. User authentication (Phase 2)
2. Broker integration
3. Self-service deposit/withdraw
4. Real money payment processing
5. Multiple trade types (only Rise/Fall)

### Assumptions Made
1. "Quill Design System" is an existing Flutter component library or will be created as part of the project
2. Admin interface for account management and deposits will be needed but is not part of frontend PRD
3. GBM formula provided in brief is the authoritative implementation
