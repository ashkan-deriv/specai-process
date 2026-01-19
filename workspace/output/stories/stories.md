# User Stories - Swipe Game
## Mobile-First Arcade Trading Platform

**Version**: 1.0  
**Date**: 2026-01-19  
**Status**: Draft  

---

# 1. EXECUTIVE SUMMARY

This document captures all user stories for the Swipe Game platform—a mobile-first arcade-style binary options trading game. The system serves two primary user types:

- **Trader (Player)**: End users who interact with the mobile app to make market predictions through swipe gestures, view animated results, and track their performance
- **Administrator**: Backend operators who manage trader accounts and financial operations (no UI in V1)

The stories are organized by user type and functional area, with service hints indicating logical platform groupings. All stories reference entities from the domain model to ensure consistent terminology and alignment with the established data architecture.

---

# 2. USER TYPES

## 2.1 Trader (Player)

**Description**: The primary end-user who engages with the Swipe Game to make binary options predictions on synthetic volatility indices. Traders interact through intuitive swipe gestures on a mobile device to predict market direction and win payouts.

**Key Characteristics**:
- Mobile-only interaction (portrait mode required)
- Seeks quick, engaging gameplay (< 5 seconds active interaction per round)
- Views candlestick charts, makes predictions via swipes, watches animated results
- Manages personal preferences (stake, market selection, theme, sound, haptics)
- Cannot fund their own account (V1 limitation)

**Access Level**: Standard  
- Can view own Account balance
- Can request Proposals and execute trades (create Contracts)
- Can view own Contracts (portfolio)
- Can view available Instruments
- Can manage local settings
- Cannot create accounts or manage funds

## 2.2 Administrator

**Description**: Backend operator responsible for managing trader accounts and financial operations. Administrators interact through API calls (no UI in V1) to create accounts, deposit funds, and process withdrawals.

**Key Characteristics**:
- API-only interaction in V1 (no user interface)
- Responsible for Account lifecycle management
- Handles all financial operations (deposits/withdrawals)
- Has full system access including all trader capabilities

**Access Level**: Full  
- Can create and manage Accounts
- Can deposit and withdraw funds (create Transactions)
- Has all Trader capabilities
- Can access any Account's data

---

# 3. USER STORIES BY TYPE

## 3.1 Trader Stories

### Account & Balance

**US-AC-T1A** As a trader, I want to view my current Account balance so that I know how much I can stake on my next trade (accounts)

**US-AC-T2B** As a trader, I want to see my balance update immediately after a trade result so that I have accurate information for my next decision (accounts)

### Trading - Proposals

**US-TR-T3C** As a trader, I want to view a 20-candle chart snapshot when I start a new round so that I can analyze the market before making my prediction (trading)

**US-TR-T4D** As a trader, I want to see my potential payout before committing to a trade so that I can make an informed decision about my prediction (trading)

**US-TR-T5E** As a trader, I want my Proposal to remain valid for 5 minutes so that I have adequate time to decide my prediction direction (trading)

**US-TR-T6F** As a trader, I want a new Proposal to be generated automatically when my settings change so that the chart always reflects my current stake and market selection (trading)

### Trading - Execution

**US-TR-T7G** As a trader, I want to swipe UP to predict the market will rise so that I can place a "rise" Contract with a simple gesture (trading)

**US-TR-T8H** As a trader, I want to swipe DOWN to predict the market will fall so that I can place a "fall" Contract with a simple gesture (trading)

**US-TR-T9I** As a trader, I want my trade to execute instantly after swiping so that the game feels responsive and engaging (trading)

### Trading - Results

**US-TR-T10J** As a trader, I want to watch the 20 continuation candles animate after my prediction so that I experience the anticipation of the result (trading)

**US-TR-T11K** As a trader, I want to see the entry marker at candle 20 and exit marker at candle 40 so that I understand where my trade started and ended (trading)

**US-TR-T12L** As a trader, I want to see a clear WIN or LOSS result after the animation completes so that I immediately know the outcome (trading)

**US-TR-T13M** As a trader, I want to see my profit amount on a WIN so that I know exactly how much I gained (trading)

**US-TR-T14N** As a trader, I want to see celebration particles on a WIN so that victories feel rewarding and fun (ui)

**US-TR-T15O** As a trader, I want to see my loss amount (stake) on a LOSS so that I understand what I lost (trading)

### Trading - Continuation

**US-TR-T16P** As a trader, I want to swipe LEFT to start a new round after seeing my result so that I can continue playing quickly (trading)

**US-TR-T17Q** As a trader, I want the next round to load automatically with a fresh Proposal so that gameplay is seamless (trading)

### Portfolio

**US-TR-T18R** As a trader, I want to view my trade history so that I can review my past Contracts and performance (trading)

**US-TR-T19S** As a trader, I want to filter my trade history by date range so that I can analyze specific time periods (trading)

**US-TR-T20T** As a trader, I want to filter my trade history by market/series type so that I can compare performance across different Instruments (trading)

**US-TR-T21U** As a trader, I want to filter my trade history by result (won/lost) so that I can review specific outcomes (trading)

**US-TR-T22V** As a trader, I want to see my all-time account summary statistics so that I can track my overall performance (trading)

**US-TR-T23W** As a trader, I want to view the full 40-candle series for any past Contract so that I can replay and analyze the trade (trading)

### Settings - Stake

**US-UI-T24X** As a trader, I want to access settings by swiping RIGHT so that I can adjust my preferences without leaving the game screen (ui)

**US-UI-T25Y** As a trader, I want to adjust my stake amount using a slider so that I can quickly set how much I want to wager (ui)

**US-UI-T26Z** As a trader, I want the stake slider to enforce $1-$1000 limits so that I stay within valid betting ranges (ui)

**US-UI-T27A** As a trader, I want my stake to default to $10 so that I can start playing immediately with a reasonable amount (ui)

### Settings - Market Selection

**US-UI-T28B** As a trader, I want to view all available Instruments so that I can choose which volatility series to trade (ui)

**US-UI-T29C** As a trader, I want to select from Vol50, Vol100, Vol200, or Vol300 markets so that I can choose my preferred volatility level (ui)

**US-UI-T30D** As a trader, I want the market to default to Vol100 so that I start with a balanced volatility option (ui)

### Settings - Preferences

**US-UI-T31E** As a trader, I want to toggle between Light, Dark, and System themes so that I can customize the visual appearance (ui)

**US-UI-T32F** As a trader, I want to toggle sound effects on or off so that I can control the audio experience (ui)

**US-UI-T33G** As a trader, I want sound effects to be ON by default so that I get the full arcade experience initially (ui)

**US-UI-T34H** As a trader, I want to toggle haptic feedback on or off so that I can control the tactile experience (ui)

**US-UI-T35I** As a trader, I want haptic feedback to be ON by default so that I get the full immersive experience initially (ui)

**US-UI-T36J** As a trader, I want my settings to persist locally so that I don't have to reconfigure them each session (ui)

### Game UI - Chart

**US-UI-T37K** As a trader, I want to see a full-screen candlestick chart so that I can focus entirely on the game (ui)

**US-UI-T38L** As a trader, I want bullish candles displayed in green so that I can quickly identify upward movement (ui)

**US-UI-T39M** As a trader, I want bearish candles displayed in red so that I can quickly identify downward movement (ui)

**US-UI-T40N** As a trader, I want the chart animation to play at 50ms per candle so that results unfold at an exciting pace (ui)

### Game UI - Device Handling

**US-UI-T41O** As a trader, I want to be reminded to rotate my device if I turn to landscape so that I maintain the optimal gaming experience (ui)

**US-UI-T42P** As a trader, I want to see a "Mobile Only" screen if I access from desktop so that I understand the app is designed for phones (ui)

### Game Over

**US-UI-T43Q** As a trader, I want to see a Game Over screen when my balance drops below $1 so that I understand I can no longer trade (ui)

**US-UI-T44R** As a trader, I want to see my final balance on the Game Over screen so that I know my ending position (ui)

### Error Handling

**US-TR-T45S** As a trader, I want to be notified if my Proposal has expired so that I understand why my swipe didn't execute (trading)

**US-TR-T46T** As a trader, I want to be notified if I have insufficient balance for my stake so that I can adjust my settings (trading)

**US-TR-T47U** As a trader, I want to be notified if my stake is outside valid limits so that I can correct it (trading)

---

## 3.2 Administrator Stories

### Account Management

**US-AC-A1A** As an administrator, I want to create a new trading Account so that a trader can participate in the game (accounts)

**US-AC-A2B** As an administrator, I want each Account to receive a unique ID with 'SW' prefix so that accounts are easily identifiable (accounts)

**US-AC-A3C** As an administrator, I want to set the Account currency at creation so that financial operations use the correct denomination (accounts)

**US-AC-A4D** As an administrator, I want to optionally set an external_id for an Account so that I can link to future broker integration (accounts)

**US-AC-A5E** As an administrator, I want to query any Account's current balance so that I can verify financial status (accounts)

### Financial Operations

**US-AC-A6F** As an administrator, I want to deposit funds to an Account so that a trader has balance to play (accounts)

**US-AC-A7G** As an administrator, I want to withdraw funds from an Account so that I can process trader withdrawals (accounts)

**US-AC-A8H** As an administrator, I want withdrawals to fail if the Account has insufficient balance so that accounts don't go negative (accounts)

**US-AC-A9I** As an administrator, I want deposit operations to be idempotent via UUID keys so that duplicate requests don't double-credit (accounts)

**US-AC-A10J** As an administrator, I want withdraw operations to be idempotent via UUID keys so that duplicate requests don't double-debit (accounts)

**US-AC-A11K** As an administrator, I want each financial operation to create a Transaction record so that I have a complete audit trail (accounts)

**US-AC-A12L** As an administrator, I want to see the updated balance and Transaction ID in operation responses so that I can confirm successful processing (accounts)

### Reporting & Audit

**US-AC-A13M** As an administrator, I want all trade operations to create STAKE and PAYOUT/ZERO Transactions so that every fund movement is tracked (accounts)

**US-AC-A14N** As an administrator, I want Transaction records to be immutable so that the audit trail cannot be altered (accounts)

---

# 4. CROSS-USER TYPE STORIES

## 4.1 Account Funding Flow

**US-XU-F1A** As an administrator, I want to deposit funds that immediately become available to the trader so that they can start playing without delay (accounts)

**US-XU-F2B** As an administrator, I want the trader's balance to reflect deposit/withdrawal changes in real-time so that both parties see consistent data (accounts)

## 4.2 Trade Audit Trail

**US-XU-A1C** As an administrator, I want access to any trader's Contract history so that I can investigate disputes or verify trading activity (trading)

**US-XU-A2D** As an administrator, I want each Contract to store the complete 40-candle series so that trade results can be independently verified (trading)

---

# 5. STORY COVERAGE MATRIX

| PRD Feature | Feature ID | Related Story IDs | User Types |
|-------------|------------|-------------------|------------|
| Account Management | FEA-AC-K3M | US-AC-A1A, US-AC-A2B, US-AC-A3C, US-AC-A4D, US-AC-A5E | Administrator |
| Deposit/Withdraw Operations | FEA-AC-P7R | US-AC-A6F, US-AC-A7G, US-AC-A8H, US-AC-A9I, US-AC-A10J, US-AC-A11K, US-AC-A12L | Administrator |
| Trade Proposal Generation | FEA-TR-L8K | US-TR-T3C, US-TR-T4D, US-TR-T5E, US-TR-T6F, US-TR-T45S, US-TR-T46T, US-TR-T47U | Trader |
| Trade Execution | FEA-TR-M9J | US-TR-T7G, US-TR-T8H, US-TR-T9I, US-TR-T10J, US-TR-T11K, US-TR-T12L, US-TR-T13M, US-TR-T14N, US-TR-T15O | Trader |
| Portfolio Management | FEA-TR-T5N | US-TR-T18R, US-TR-T19S, US-TR-T20T, US-TR-T21U, US-TR-T22V, US-TR-T23W | Trader |
| Instrument Listing | FEA-MK-Q2M | US-UI-T28B, US-UI-T29C, US-UI-T30D | Trader |
| Game Screen UI | FEA-UI-A1B | US-UI-T37K, US-UI-T38L, US-UI-T39M, US-UI-T40N, US-AC-T1A, US-TR-T16P, US-TR-T17Q | Trader |
| Result Overlay | FEA-UI-X9Z | US-TR-T12L, US-TR-T13M, US-TR-T14N, US-TR-T15O, US-AC-T2B | Trader |
| Settings Sheet | FEA-UI-V3C | US-UI-T24X, US-UI-T25Y, US-UI-T26Z, US-UI-T27A, US-UI-T29C, US-UI-T30D, US-UI-T31E, US-UI-T32F, US-UI-T33G, US-UI-T34H, US-UI-T35I, US-UI-T36J | Trader |
| Mobile Restrictions | FEA-UI-D4E | US-UI-T41O, US-UI-T42P | Trader |
| Game Over Screen | FEA-UI-F5G | US-UI-T43Q, US-UI-T44R | Trader |
| Transaction Audit Trail | Appendix D | US-AC-A13M, US-AC-A14N, US-XU-A1C, US-XU-A2D | Administrator, Trader |

---

# 6. SERVICE DISTRIBUTION SUMMARY

## 6.1 Service Hint Distribution

| Service Hint | Story Count | Primary User Type | Description |
|--------------|-------------|-------------------|-------------|
| accounts | 18 | Administrator | Account lifecycle, balance management, transactions |
| trading | 23 | Trader | Proposals, contracts, trade execution, portfolio |
| ui | 18 | Trader | Game screen, settings, device handling, visual feedback |

## 6.2 Service Boundaries

### Accounts Service (AC)
**Entities**: Account, Transaction  
**Stories**: US-AC-* (all account and transaction-related stories)  
**Responsibilities**:
- Account creation and management
- Balance queries and updates
- Deposit/withdraw operations
- Transaction recording and audit trail

### Trading Service (TR)
**Entities**: Proposal, Contract  
**Stories**: US-TR-* (all proposal, contract, and portfolio stories)  
**Responsibilities**:
- Proposal generation with GBM candles
- Trade execution and result evaluation
- Portfolio queries and filtering
- Contract storage and retrieval

### Market Service (MK)
**Entities**: Instrument  
**Stories**: Accessed via UI stories (US-UI-T28B, US-UI-T29C, US-UI-T30D)  
**Responsibilities**:
- Instrument listing and reference data
- Volatility parameters for series generation

### UI/Frontend (UI)
**Stories**: US-UI-* (all frontend interaction stories)  
**Responsibilities**:
- Game screen rendering
- Gesture handling
- Settings management
- Device restrictions enforcement
- Visual feedback and animations

## 6.3 Cross-Service Patterns

| Pattern | From | To | Stories |
|---------|------|-----|---------|
| Balance Validation | Trading | Accounts | US-TR-T46T |
| Balance Update | Trading | Accounts | US-TR-T12L, US-AC-T2B |
| Instrument Lookup | Trading | Market | US-UI-T28B, US-UI-T29C |
| Audit Recording | Trading | Accounts | US-AC-A13M, US-XU-A2D |

---

# 7. DOMAIN ENTITY MAPPING

| Domain Entity | Entity ID | Related Stories |
|---------------|-----------|-----------------|
| Account | ENT-AC-K3M | US-AC-T1A, US-AC-T2B, US-AC-A1A through US-AC-A5E, US-XU-F1A, US-XU-F2B |
| Transaction | ENT-AC-T7R | US-AC-A11K, US-AC-A12L, US-AC-A13M, US-AC-A14N |
| Proposal | ENT-TR-L8K | US-TR-T3C through US-TR-T6F, US-TR-T45S through US-TR-T47U |
| Contract | ENT-TR-M9J | US-TR-T7G through US-TR-T17Q, US-TR-T18R through US-TR-T23W, US-XU-A1C, US-XU-A2D |
| Instrument | ENT-MK-Q2M | US-UI-T28B, US-UI-T29C, US-UI-T30D |

---

# GLOSSARY

| Term | Definition | Domain Entity |
|------|------------|---------------|
| Account | Trading account with balance | ENT-AC-K3M |
| Transaction | Immutable record of financial operation | ENT-AC-T7R |
| Proposal | Pending trade offer with 20-candle snapshot | ENT-TR-L8K |
| Contract | Executed trade with full 40-candle series | ENT-TR-M9J |
| Instrument | Volatility index definition | ENT-MK-Q2M |
| Stake | Amount wagered on a single trade | Value Object |
| Payout | Amount returned if trade wins | Value Object |
| Rise Contract | Trade predicting price will go up | Direction = "up" |
| Fall Contract | Trade predicting price will go down | Direction = "down" |

---

# CHANGELOG

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2026-01-19 | Archi | Initial user stories creation |
