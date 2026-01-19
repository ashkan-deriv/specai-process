# API Specifications Preferences

## Overview
This document tracks all user directives, decisions, and clarifications that affect API specifications.
**Important**: This document represents the CURRENT desired state, not a history of changes.

## Mode History
- 2026-01-19: New Mode - Created accounts public API specification
- 2026-01-19: New Mode - Created market public API specification
- 2026-01-19: New Mode - Created trading public API specification

## Modification Directives
No modification directives at this time.

## User Input Log

### Entry 1: General API Preferences
**Type**: Question/Answer
**Question**: Before I proceed with detailed API design and specification for the accounts public API, is there anything specific about endpoint design, data formats, or error handling you'd like to mention? Any particular API patterns or standards you want to follow?
**Final User Decision**: Use defaults from workspace preferences (REST API, OpenAPI 3.0, JWT authentication, URL path versioning)
**Context**: First API being developed, establishing baseline patterns
**Impact**: All API specifications will follow workspace defaults without additional constraints
**Date**: 2026-01-19

## Decision Categories

### Endpoint Design Patterns
**Decision**: RESTful resource-oriented URLs with URL path versioning (v1)
**Rationale**: Follows workspace preferences for REST APIs
**Alternatives Considered**: Query parameter versioning, header versioning
**Trade-offs**: URL versioning is explicit but requires path changes for version updates
**Related Entries**: Entry 1

### Data Model Strategy
**Decision**: JSON with decimal strings for monetary values, ISO 8601 timestamps
**Rationale**: Decimal strings avoid floating-point precision issues; ISO 8601 is standard
**Alternatives Considered**: Integer cents, Unix timestamps
**Trade-offs**: String parsing required client-side, but preserves precision
**Related Entries**: Entry 1

### Error Handling
**Decision**: Consistent error response format with unique error codes (ERR-[SERVICE]-[3CHAR])
**Rationale**: Allows programmatic error handling and clear documentation
**Alternatives Considered**: HTTP status codes only, nested error objects
**Trade-offs**: Requires maintaining error code registry
**Related Entries**: Entry 1

### Authentication Methods
**Decision**: Account-based access control for V1; JWT planned for Phase 2
**Rationale**: Simplifies V1 development while supporting future auth enhancement
**Alternatives Considered**: Immediate JWT implementation, API keys
**Trade-offs**: Less secure in V1, but acceptable for initial release
**Related Entries**: Entry 1

## Step-Specific Sections

### General API Standards
- Base URL: `https://api.swipegame.io`
- Content-Type: `application/json`
- Character Encoding: UTF-8
- Date Format: ISO 8601 (`YYYY-MM-DDTHH:mm:ss.sssZ`)
- Currency Format: 3-letter ISO 4217 code (uppercase)
- Monetary Values: Decimal strings with 2 decimal places

### Service-Specific Preferences

#### [accounts] Public API
- SW-prefixed account IDs
- Idempotency required for deposit/withdraw operations
- Transaction records created for all balance changes
- SERIALIZABLE isolation for financial operations

#### [market] Public API
- Read-only API (no CRUD operations for instruments)
- No authentication required for V1 (reference data is public)
- Instruments are system-defined reference data
- Decimal strings for all numeric parameters (volatility, initial_value, etc.)
- Default instrument indicated via is_default boolean field
- Supports active_only filter for tradeable instruments

#### [trading] Public API
- Proposals expire after 5 minutes (fixed TTL, not configurable)
- One active proposal per account at a time
- Creating new proposal invalidates previous unused proposal
- Stake range: $1.00 - $1,000.00
- Payout formula: stake / 0.53 (approximately 1.887x)
- Tie condition (equal entry/exit prices) results in loss
- Full 40-candle series stored for audit (20 snapshot + 20 continuation)
- Decimal strings for candle prices (3 decimal places)
- Decimal strings for monetary values (2 decimal places)
- Pagination defaults: 50 items, max 100
- Account summary always shows all-time statistics
- Contract access requires account ownership verification
