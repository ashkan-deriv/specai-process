# User Stories Preferences

## Overview
This document tracks all user directives, decisions, and clarifications that affect user story creation for the Swipe Game platform.
**Important**: This document represents the CURRENT desired state, not a history of changes.

## Mode History
- 2026-01-19: New Mode - Initial creation of user stories from PRD and domain model

## Modification Directives
No modifications applied yet. This is the initial creation.

## User Input Log

### Entry 1: Story Creation Approach
**Type**: Question/Answer
**Question**: Before I proceed with creating user stories and platform hints, is there anything specific about user interactions, story coverage, or platform boundaries you'd like to mention? Any particular user journeys or edge cases you want to ensure are captured?
**Final User Decision**: No special requirements - proceed with standard user stories based on the PRD and domain model
**Context**: New Mode checkpoint to gather story-specific guidance before creation
**Impact**: Stories created following standard approach covering all PRD features and domain entities
**Date**: 2026-01-19

## Decision Categories

### User Type Definitions
**Decision**: Two user types identified - Trader (Player) and Administrator
**Rationale**: PRD Section 2.2 explicitly defines these two user types with distinct capabilities
**Alternatives Considered**: 
- Separate "Player" and "Trader" types (rejected - same user with different framing)
- System actor for GBM generation (rejected - internal implementation detail)
**Trade-offs**: Administrator has no UI in V1, so admin stories are API-only
**Related Entries**: Entry 1

### Platform Hint Strategy
**Decision**: Three-service hint grouping (accounts, trading, ui)
**Rationale**: 
- Aligns with domain model's three bounded contexts (Accounts, Trading, Market)
- Market context absorbed into ui hints since Instrument is reference data accessed through UI
- Clean separation of concerns with minimal cross-service patterns
**Alternatives Considered**:
- Four services including separate "market" service (rejected - Instrument is reference data with no direct user CRUD)
- Two services (backend/frontend) (rejected - too coarse, loses domain alignment)
**Trade-offs**: Market/Instrument operations grouped with UI may need revisiting if Instrument management becomes more complex
**Related Entries**: Entry 1

### Coverage Strategy
**Decision**: Comprehensive coverage of all PRD features with error handling
**Rationale**: User requested standard approach covering all requirements
**Alternatives Considered**: 
- Core-first approach (defer edge cases)
- Error-handling first approach (prioritize failure scenarios)
**Trade-offs**: 59 total stories is comprehensive but manageable; no deferral of features
**Related Entries**: Entry 1

### Story Priorities
**Decision**: All stories created at equal priority level (priorities defined in PRD features, not stories)
**Rationale**: PRD already defines P0/P1 feature priorities; story-level priorities would duplicate
**Alternatives Considered**: Mirror PRD priority in story metadata
**Trade-offs**: Simpler story structure; priority derived from PRD traceability
**Related Entries**: Entry 1

## Step-Specific Sections

### User Type Definitions

#### Trader (Player)
- **Primary Role**: End user who plays the swipe game
- **Interaction Mode**: Mobile app with swipe gestures
- **Access Boundaries**: Own account data only; cannot fund account
- **Session Pattern**: Quick, engaging rounds (< 5 seconds active interaction)

#### Administrator
- **Primary Role**: Backend operator managing accounts and funds
- **Interaction Mode**: API-only (no UI in V1)
- **Access Boundaries**: Full system access
- **Session Pattern**: As-needed account management and fund operations

### Platform Hint Strategy

#### Guiding Principles
1. **Domain Alignment**: Service hints align with domain model bounded contexts
2. **Ownership Clarity**: Each story's hint indicates primary responsible service
3. **Cross-Service Awareness**: Cross-user stories explicitly note service boundaries

#### Service Hint Definitions
| Hint | Domain | Primary Entities | Story Count |
|------|--------|------------------|-------------|
| accounts | Accounts (AC) | Account, Transaction | 18 |
| trading | Trading (TR) | Proposal, Contract | 23 |
| ui | Frontend | - | 18 |

#### Special Cases
- **Market/Instrument**: Grouped with `ui` since Instruments are reference data displayed in settings
- **Cross-service stories**: US-XU-* prefix indicates cross-user-type stories spanning multiple services

### Coverage Strategy

#### Edge Cases Included
- Proposal expiration (US-TR-T45S)
- Insufficient balance (US-TR-T46T)
- Invalid stake (US-TR-T47U)
- Game over state (US-UI-T43Q, US-UI-T44R)
- Device orientation (US-UI-T41O)
- Desktop access (US-UI-T42P)

#### Administrative Functions
- Account creation (US-AC-A1A through US-AC-A4D)
- Balance queries (US-AC-A5E)
- Deposit/withdraw (US-AC-A6F through US-AC-A12L)
- Audit trail (US-AC-A13M, US-AC-A14N)

#### Cross-User Interactions
- Balance synchronization (US-XU-F1A, US-XU-F2B)
- Audit access (US-XU-A1C, US-XU-A2D)
