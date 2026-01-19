# Product Requirements Document (PRD) - Swipe Game
## Mobile-First Arcade Trading Platform

**Version**: 1.0  
**Date**: 2026-01-19  
**Status**: Draft  

---

# 1. EXECUTIVE SUMMARY

## 1.1 Product Vision
A mobile-first arcade-style platform that gamifies binary options trading through intuitive swipe gestures, where users predict market direction (up/down) on custom volatility indices generated via Geometric Brownian Motion (GBM).

## 1.2 Success Metrics
- **Primary KPI**: User engagement rate - average games played per session ≥ 10
- **Secondary KPIs**: 
  - Trade execution success rate ≥ 99.9%
  - API response time < 200ms (p95)
  - Frontend swipe response < 100ms

---

# 2. BUSINESS CONTEXT

## 2.1 Problem Statement
Traditional binary options trading interfaces are complex and intimidating for casual users. Swipe Game transforms the trading experience into an arcade-style game where users can predict market movements through simple, intuitive swipe gestures on synthetic volatility indices.

## 2.2 Target Users
| User Type | Primary Need | Success Criteria |
|-----------|--------------|------------------|
| Trader/Player | Simple, engaging way to trade binary options | Complete game round in < 5 seconds active interaction |
| Administrator | Manage user accounts and funds | Deposit/withdraw funds with idempotent operations |

## 2.3 Business Constraints
- **Regulatory**: Transaction audit trails required for all financial operations; no personal data (PII) stored
- **Security**: Account-based access control; ownership verification for contract access
- **Operational**: 
  - Platform must be self-sufficient with no external service dependencies
  - Full 40-candle series must be stored for each trade for audit purposes
  - All trade operations must be atomic transactions

---

# 3. FUNCTIONAL REQUIREMENTS

## 3.1 Core Features

### Feature: Account Management (FEA-AC-K3M)
- **Priority**: P0
- **User Story**: As an administrator, I want to create and manage trading accounts so that traders can participate in the game
- **Acceptance Criteria**:
  - Account creation returns unique ID with 'SW' prefix (e.g., SW1001)
  - Account supports single currency (3-letter code, uppercase)
  - Balance can be queried at any time
  - Optional external_id for future broker integration
- **Dependencies**: N/A

### Feature: Deposit/Withdraw Operations (FEA-AC-P7R)
- **Priority**: P0
- **User Story**: As an administrator, I want to deposit and withdraw funds from accounts so that traders have balance to play
- **Acceptance Criteria**:
  - Deposits credit funds to account balance
  - Withdrawals debit funds (fail if insufficient balance)
  - Both operations are idempotent via UUID keys
  - Transaction records created for each operation
  - Response includes updated balance and transaction ID
- **Dependencies**: FEA-AC-K3M

### Feature: Trade Proposal Generation (FEA-TR-L8K)
- **Priority**: P0
- **User Story**: As a trader, I want to view a chart snapshot before placing a trade so that I can make an informed prediction
- **Acceptance Criteria**:
  - Returns 20 OHLC candles generated via GBM
  - Includes proposal ID valid for 5 minutes (fixed TTL)
  - Shows potential payout based on stake and 3% commission
  - Only one active proposal per account at a time
  - Creating new proposal invalidates previous unused proposal
  - Validates stake range ($1.00 - $1,000.00)
  - Validates sufficient account balance
- **Dependencies**: FEA-AC-K3M

### Feature: Trade Execution (FEA-TR-M9J)
- **Priority**: P0
- **User Story**: As a trader, I want to execute a trade with my prediction so that I can win or lose based on market movement
- **Acceptance Criteria**:
  - Accepts proposal ID and direction (up/down)
  - Validates proposal exists, not used, not expired
  - Generates 20 continuation candles from reference close
  - Evaluates result: WIN if direction prediction correct (strictly higher/lower)
  - TIE condition (equal prices) results in LOSS
  - Deducts stake, credits payout if won
  - Returns full trade result with continuation candles
  - All operations atomic within single transaction
- **Dependencies**: FEA-TR-L8K

### Feature: Portfolio Management (FEA-TR-T5N)
- **Priority**: P1
- **User Story**: As a trader, I want to view my trading history so that I can track my performance
- **Acceptance Criteria**:
  - Lists trades with pagination (default 50, max 100)
  - Supports filtering by date range, series type, and result
  - Returns all-time account summary statistics (total trades, win rate, net P&L)
  - Individual trade retrieval includes full 40-candle series
  - Ownership verification for contract access
- **Dependencies**: FEA-TR-M9J

### Feature: Instrument Listing (FEA-MK-Q2M)
- **Priority**: P1
- **User Story**: As a trader, I want to see available volatility indices so that I can choose which market to trade
- **Acceptance Criteria**:
  - Returns all 4 volatility series (Vol50, Vol100, Vol200, Vol300)
  - Each instrument includes symbol, name, description, volatility factor
  - Indicates whether instrument is active for trading
- **Dependencies**: None (used by FEA-UI-V3C)

### Feature: Game Screen UI (FEA-UI-A1B)
- **Priority**: P0
- **User Story**: As a trader, I want a full-screen candlestick chart so that I can focus on the game
- **Acceptance Criteria**:
  - Displays 20 candles in snapshot phase
  - Animates 20 continuation candles in result phase (50ms per candle)
  - Shows entry marker at candle 20, exit marker at candle 40
  - Bullish candles green, bearish candles red
  - Balance indicator in top header
  - Swipe gestures: UP (buy rise), DOWN (buy fall), RIGHT (settings), LEFT (continue)
- **Dependencies**: FEA-TR-L8K, FEA-TR-M9J

### Feature: Result Overlay (FEA-UI-X9Z)
- **Priority**: P0
- **User Story**: As a trader, I want to clearly see my trade result so that I know if I won or lost
- **Acceptance Criteria**:
  - Displays after 1-second chart animation completes
  - WIN: Green overlay with profit amount and 15 celebration particles
  - LOSS: Red overlay with loss amount (stake), no particles
  - Shows updated balance
  - Swipe LEFT to continue to next round
- **Dependencies**: FEA-UI-A1B

### Feature: Settings Sheet (FEA-UI-V3C)
- **Priority**: P1
- **User Story**: As a trader, I want to configure my trading preferences so that I can customize my experience
- **Acceptance Criteria**:
  - Slide-out bottom sheet (not separate screen)
  - Stake adjustment slider ($1 - $1,000, default $10)
  - Market/series dropdown (Vol50, Vol100, Vol200, Vol300, default Vol100)
  - Theme toggle (Light/Dark/System)
  - Sound effects toggle (default On)
  - Haptic feedback toggle (default On)
  - Settings changes invalidate current proposal and auto-fetch new one
  - Settings persist locally
- **Dependencies**: FEA-MK-Q2M

### Feature: Mobile Restrictions (FEA-UI-D4E)
- **Priority**: P0
- **User Story**: As a product owner, I want the app to only work on mobile in portrait mode so that the experience is optimized
- **Acceptance Criteria**:
  - Landscape orientation shows "Rotate Your Device" screen
  - Desktop/tablet (width > 480px) shows "Mobile Only" screen
  - Enforced via MobileOnlyWrapper component
- **Dependencies**: N/A

### Feature: Game Over Screen (FEA-UI-F5G)
- **Priority**: P1
- **User Story**: As a trader, I want to know when I can no longer play so that I understand my account status
- **Acceptance Criteria**:
  - Triggered when balance < $1.00 (minimum stake)
  - Shows final balance
  - Placeholder for future deposit functionality
- **Dependencies**: FEA-AC-K3M

## 3.2 User Roles & Permissions
| Role | Capabilities | Restrictions |
|------|--------------|--------------|
| Trader | View account, request proposals, execute trades, view portfolio, change settings | Cannot deposit/withdraw funds |
| Administrator | Create accounts, deposit/withdraw funds, all trader capabilities | N/A (full access) |

## 3.3 Business Rules

### Trading Rules
- BR-TR-A1B: IF direction = "up" AND close_40 > close_20 THEN result = "won"
- BR-TR-C2D: IF direction = "up" AND close_40 ≤ close_20 THEN result = "lost"
- BR-TR-E3F: IF direction = "down" AND close_40 < close_20 THEN result = "won"
- BR-TR-G4H: IF direction = "down" AND close_40 ≥ close_20 THEN result = "lost"
- BR-TR-I5J: IF close_40 = close_20 THEN result = "lost" (tie rule)

### Payout Rules
- BR-TR-K6L: Payout formula: payout = stake / (0.50 + 0.03) = stake / 0.53 ≈ 1.887x stake
- BR-TR-M7N: IF result = "won" THEN credit payout to account
- BR-TR-O8P: IF result = "lost" OR result = "tie" THEN payout = $0

### Proposal Rules
- BR-TR-Q9R: IF proposal age > 5 minutes THEN proposal expired
- BR-TR-S0T: IF new proposal created THEN invalidate previous unused proposal for same account
- BR-TR-U1V: IF settings (stake or series) changed THEN current proposal invalid

### Account Rules
- BR-AC-W2X: IF balance < stake THEN reject proposal/trade request
- BR-AC-Y3Z: IF balance < $1.00 THEN trigger game over state

### Stake Rules
- BR-TR-A4B: IF stake < $1.00 THEN reject with INVALID_STAKE
- BR-TR-C5D: IF stake > $1,000.00 THEN reject with INVALID_STAKE
- BR-TR-E6F: Stake precision must be exactly 2 decimal places

---

# 4. NON-FUNCTIONAL REQUIREMENTS

## 4.1 Performance
| Metric | Requirement | Critical Threshold |
|--------|-------------|-------------------|
| API Response Time | < 200ms p95 | < 500ms p99 |
| Swipe Response | < 100ms visual feedback | < 150ms |
| Chart Animation | 50ms per candle (1s total) | Must not drop frames |
| Initial Load | < 3 seconds | < 5 seconds |
| Concurrent Users | 1,000 simultaneous | 500 minimum |
| Memory Usage (App) | < 100MB | < 150MB |

## 4.2 Security
- **Authentication**: Account-based (account_id as identifier); full auth deferred to Phase 2
- **Data Protection**: 
  - No PII storage (no email, name, address)
  - All financial transactions logged with full audit trail
  - Transaction idempotency via UUID keys
- **Access Control**: 
  - Account ownership verified for all account-specific operations
  - Contracts only accessible by owning account

---

# 5. TECHNICAL SPECIFICATIONS

## 5.1 Technology Choices
- **Frontend**: Flutter (iOS, Android, Web)
  - State Management: Riverpod (StateNotifier pattern)
  - UI Components: Quill Design System (Flutter)
  - Chart Rendering: CustomPainter
  - Audio: audioplayers package
  - Routing: go_router
- **Backend**: Go with Gin framework
- **Database**: PostgreSQL (self-managed on AWS)
- **Hosting**: AWS with Docker containers, GitHub Actions CI/CD

## 5.2 External Dependencies
[N/A] - Platform is explicitly self-sufficient with no external service dependencies.

## 5.3 Data Requirements
- **Data Volume**: 
  - 40 OHLC candles per trade (stored as JSONB)
  - Estimated 1KB per contract record
  - Proposal data: temporary, cleaned after expiration
- **Backup**: Daily automated backups, 30-day retention
- **Privacy**: No PII collected or stored; account identified only by system-generated ID

---

# 6. IMPLEMENTATION GUIDANCE

## 6.1 Development Priorities

### Phase 1: Foundation
1. Flutter app setup with Quill Design System
2. Basic UI shell (game screen, settings sheet)
3. Mobile/portrait restrictions (MobileOnlyWrapper)
4. Backend account management endpoints

### Phase 2: Trading Core
1. GBM series generation algorithm
2. SwipeProposal and SwipeTrade endpoints
3. Candlestick chart rendering
4. Swipe gesture detection
5. Trade flow (place → animate → result)
6. Atomic transaction handling

### Phase 3: Configuration
1. Settings sheet (stake, series selection)
2. Theme, sound, haptic toggles
3. Local settings persistence
4. Validation and error handling

### Phase 4: Portfolio & Polish
1. SwipePortfolio and SwipeContract endpoints
2. Animations (chart, particles, overlays)
3. Sound effects and haptic feedback
4. Error states and edge cases

### Phase 5: Production
1. Full API error handling
2. Performance optimization
3. Testing (70% coverage target)
4. Production deployment

## 6.2 Key Decisions
- **Database**: Self-managed PostgreSQL on AWS (not Supabase as mentioned in brief)
- **Broker Integration**: `external_id` field supported but broker integration is future scope, not V1
- **Funds Flow**: V1 uses admin-deposited funds only; no self-service deposit/withdraw for traders
- **Proposal TTL**: Fixed at 5 minutes (not configurable)
- **Candle Timeframe**: Synthetic/abstract (no real-world time mapping)
- **Portfolio Summary**: Always shows all-time account statistics regardless of filters applied
- **Trade Type**: Fixed to Rise/Fall contracts only (not user-configurable)

---

# 7. ACCEPTANCE CRITERIA

## 7.1 Definition of Done
- All P0 features implemented and tested
- All P1 features implemented and tested
- Test coverage ≥ 70%
- Security requirements met (no PII, audit trails, idempotency)
- Performance targets achieved
- API documentation complete (OpenAPI 3.0)
- User-facing error messages implemented

## 7.2 Launch Readiness
- [ ] All P0 features complete (Account, Proposal, Trade, Game UI, Result Overlay, Mobile Restrictions)
- [ ] All P1 features complete (Portfolio, Instruments, Settings, Game Over)
- [ ] Backend API fully functional (9 endpoints)
- [ ] GBM series generation verified accurate
- [ ] Transaction atomicity tested
- [ ] Full 40-candle series storage verified
- [ ] Payout calculation correct (3% commission)
- [ ] Idempotency working for deposits/withdrawals
- [ ] Proposal expiration and invalidation logic working
- [ ] Swipe gestures responsive (<100ms)
- [ ] Chart animation smooth (50ms/candle)
- [ ] Win/loss evaluation matches backend
- [ ] Balance updates correctly
- [ ] Settings persist locally
- [ ] Mobile-only, portrait-only enforced
- [ ] Game over at balance < $1
- [ ] Security review passed
- [ ] Performance testing complete
- [ ] User acceptance testing complete

---

# APPENDICES

## A. Glossary
| Term | Definition |
|------|------------|
| GBM | Geometric Brownian Motion - mathematical model for generating random price series |
| OHLC | Open, High, Low, Close - four price points defining a candlestick |
| Rise Contract | Trade predicting price will go up (close_40 > close_20) |
| Fall Contract | Trade predicting price will go down (close_40 < close_20) |
| Proposal | Pre-trade snapshot containing 20 candles and payout calculation |
| Snapshot Phase | Initial game phase showing 20 static candles |
| Result Phase | Game phase animating 20 continuation candles and showing outcome |
| Volatility Index | Synthetic trading instrument with specific volatility parameter |
| Stake | Amount wagered on a single trade |
| Payout | Amount returned if trade wins (stake / 0.53) |

## B. Volatility Series Parameters
| Series | Initial Value | Volatility | Interest Rate | Quanto Drift | Precision |
|--------|---------------|------------|---------------|--------------|-----------|
| Vol50 | 10,000 | 50% (0.50) | 0 | 0 | 0.001 |
| Vol100 | 50,000 | 100% (1.00) | 0 | 0 | 0.001 |
| Vol200 | 100,000 | 200% (2.00) | 0 | 0 | 0.001 |
| Vol300 | 200,000 | 300% (3.00) | 0 | 0 | 0.001 |

## C. API Error Codes
| Code | HTTP Status | Description |
|------|-------------|-------------|
| ACCOUNT_NOT_FOUND | 404 | Account ID doesn't exist |
| INSUFFICIENT_BALANCE | 402 | Balance < stake |
| INVALID_STAKE | 400 | Stake outside allowed range ($1-$1000) |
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

## D. Transaction Types
| Type | Description |
|------|-------------|
| DEPOSIT | External funds added to account |
| WITHDRAW | External funds removed from account |
| STAKE | Funds deducted for trade |
| PAYOUT | Winnings credited to account |
| ZERO | Zero payout recorded (loss/tie) |

## E. Technical Standards
- **API Style**: REST with OpenAPI 3.0 documentation
- **API Versioning**: URL path versioning (v1)
- **Code Coverage**: 70% minimum
- **Linting**: golangci-lint (Go), flutter_lints (Flutter)
- **Code Formatting**: gofmt (Go), dart format (Flutter)
- **Git Strategy**: Feature branches with PR reviews

---

# CHANGELOG

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2026-01-19 | Archi | Initial PRD creation |
