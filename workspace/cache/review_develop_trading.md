# Architecture & Security Review: trading

## Executive Summary

The trading service implementation demonstrates solid engineering practices with proper layered architecture, atomic transaction handling, and comprehensive error management. The codebase is well-organized with clear separation of concerns. However, the review identified several security and architectural concerns that should be addressed before production deployment, including missing rate limiting, interface type safety issues, lack of observability infrastructure, and missing integration tests.

**Overall Assessment**: The service is functionally complete but requires security hardening and operational improvements for production readiness.

---

## Security Findings

| Severity | File:Line | Issue | Fix |
|----------|-----------|-------|-----|
| High | [`cmd/trading/main.go:180`](workspace/code/trading/cmd/trading/main.go:180) | Interface type mismatch - `mockAccountService.GetBalance` returns `interface{}` but `AccountService` interface expects `decimal.Decimal`. This creates a type mismatch that could cause runtime panics when real service is integrated. | Change mock method signature to return `(decimal.Decimal, error)` and update all mock methods to match interface types properly |
| High | [`handlers/handlers.go:1`](workspace/code/trading/handlers/handlers.go:1) | No rate limiting implemented despite API spec requiring 10/min for proposals/trades, 60/min for portfolio queries. Without rate limiting, the service is vulnerable to DoS attacks and abuse. | Add rate limiting middleware using `golang.org/x/time/rate` or similar. Implement per-account rate limiting as specified |
| Medium | [`handlers/handlers.go:292`](workspace/code/trading/handlers/handlers.go:292) | Ownership verification relies on query parameter `account_id` without authentication. In V1 model, any client can claim to be any account. | Document this as a known V1 limitation; implement proper authentication/authorization before V2 |
| Medium | [`service/service.go:260-268`](workspace/code/trading/service/service.go:260) | Account service errors may expose internal implementation details via error messages when wrapped with `fmt.Errorf`. | Sanitize error messages before logging; ensure only safe error details reach client responses |
| Low | [`Dockerfile:43`](workspace/code/trading/Dockerfile:43) | Container runs as root user (no `USER` instruction). Running as non-root reduces attack surface if container is compromised. | Add non-root user: `RUN adduser -D -s /bin/sh appuser` and `USER appuser` before CMD |

---

## Architectural Concerns

| Severity | Component | Issue | Recommendation |
|----------|-----------|-------|----------------|
| High | Service Layer | No timeout on external service calls - `accountService.GetBalance()`, `DebitAccount()`, etc. have no context deadline. A hanging accounts service would block trading service indefinitely. | Wrap external calls with `context.WithTimeout()` (e.g., 5s timeout). Add circuit breaker pattern using `sony/gobreaker` or similar |
| High | Database | No proposal cleanup mechanism - expired proposals accumulate in database indefinitely. The `idx_proposals_expires` index exists but no background job uses it. | Implement a background goroutine that periodically deletes expired proposals (e.g., every 5 minutes via `DELETE FROM proposals WHERE expires_at < NOW()`) |
| Medium | Health Check | Health endpoint doesn't verify external dependencies (accounts, market services) despite specification requiring it. | Add dependency checks to [`handlers/handlers.go:308`](workspace/code/trading/handlers/handlers.go:308) - ping accounts and market services if available |
| Medium | Observability | No metrics collection infrastructure - performance targets (150ms p95 for proposals, etc.) cannot be verified or monitored in production. | Add Prometheus metrics middleware: request duration histogram, request counter by status, active connections gauge |
| Medium | Observability | No distributed tracing or request correlation IDs - debugging issues across service boundaries is difficult. | Add correlation ID middleware; pass trace ID via context; include in all log entries |
| Low | Repository | [`repository/repository.go:391-509`](workspace/code/trading/repository/repository.go:391) duplicates code from main repository for transactional operations. This violates DRY and increases maintenance burden. | Refactor to use a common Executor interface that both `*sqlx.DB` and `*sqlx.Tx` satisfy, share implementation |

---

## Code Quality Issues

| Severity | File:Line | Issue | Improvement |
|----------|-----------|-------|-------------|
| Medium | [`gbm/generator.go:132`](workspace/code/trading/gbm/generator.go:132) | Magic number `100.0` - volatility is divided by 100 without documentation explaining why. This makes the algorithm harder to understand and maintain. | Add comment: `// Divide by 100 to convert percentage volatility to decimal form for sub-tick movements` or make this a named constant |
| Medium | [`config/config.go:21`](workspace/code/trading/config/config.go:21) | Environment variable `PROPOSAL_TTL` doesn't match spec which says `PROPOSAL_TTL_MINUTES`. This could cause deployment confusion. | Rename envconfig tag to `PROPOSAL_TTL_MINUTES` for spec consistency, or document the difference |
| Low | [`service/service.go:22-26`](workspace/code/trading/service/service.go:22) | `AccountService` interface uses `interface{}` for return types of `DebitAccount`, `CreditAccount`, `RecordZeroPayout`. Loses type safety. | Change return types to concrete types (e.g., `*Transaction` or a defined result type) |
| Low | [`handlers/dto.go:20-21`](workspace/code/trading/handlers/dto.go:20) | `ListContractsQuery.Limit` and `Offset` have no default binding - zero values passed through without validation in some paths. | Add `default:"50"` to Limit, ensure handlers always set defaults before passing to service |
| Low | [`models/direction.go`](workspace/code/trading/models/direction.go:1) | Missing file in review - referenced but not provided. Ensure `Direction.String()` method handles all cases properly. | Verify direction model has proper String() implementation and handles unknown values |

---

## Best Practices Violations

| Area | Current Practice | Recommended Practice | Priority |
|------|-----------------|---------------------|----------|
| Testing | Unit tests only (508 lines); no integration tests with database | Add integration tests using `testcontainers-go` for PostgreSQL; test full request → DB → response flow | High |
| Testing | No concurrent execution tests for trade atomicity | Add tests that simulate concurrent trades on same account to verify SERIALIZABLE isolation works | Medium |
| Configuration | No `.env.example` file | Create `.env.example` with documented variables for developer onboarding | Low |
| Error Handling | Context cancellation not checked in long operations | Add `select { case <-ctx.Done(): return ctx.Err() }` checks in loops and before expensive operations | Medium |
| Logging | Log level for request errors is always ERROR even for client errors (4xx) | Use WARN for 4xx errors, ERROR for 5xx; add request_id to all log entries | Low |
| Database | No connection pool metrics | Add logging/metrics for pool utilization (`db.Stats()`) | Low |

---

## Positive Findings

- **Excellent transaction handling**: SERIALIZABLE isolation with proper retry logic for serialization conflicts demonstrates strong understanding of concurrent access patterns.
- **Well-designed GBM algorithm**: Crypto-seeded RNG, proper mathematical formula implementation, and clear candle construction with mutex protection shows careful attention to the core business logic.
- **Clean architecture**: Clear separation between handlers, service, repository, and models layers with appropriate abstraction levels for a Score 5 complexity service.

---

## Top 5 Priority Actions

1. **Fix interface type safety in mock services** ([`main.go:180`](workspace/code/trading/cmd/trading/main.go:180)) - This will cause runtime errors when integrating with real accounts service. Change mock return types to match interface definitions.

2. **Implement rate limiting middleware** ([`handlers/handlers.go`](workspace/code/trading/handlers/handlers.go:1)) - Critical security requirement per API spec. Without it, the service is vulnerable to abuse and DoS.

3. **Add timeouts to external service calls** ([`service/service.go`](workspace/code/trading/service/service.go:1)) - A hanging dependency should not bring down the trading service. Implement 5-second timeouts with proper error handling.

4. **Implement proposal cleanup job** - Expired proposals will accumulate indefinitely, degrading database performance. Add periodic cleanup of `proposals WHERE expires_at < NOW()`.

5. **Add integration tests** ([`tests/`](workspace/code/trading/tests/service_test.go:1)) - Current tests only verify isolated logic. Add database integration tests to verify the complete flow and concurrent access behavior.

---

## Conclusion

- **Review Status**: **CONDITIONAL PASS** - Core functionality is solid, but security and operational concerns need addressing
- **Production Readiness**: **NO** - Requires rate limiting, interface fixes, and timeout handling before production deployment
- **Security Posture**: **NEEDS_ATTENTION** - Rate limiting and interface type safety are the main concerns
- **Technical Debt Assessment**: **MEDIUM** - Code duplication in repository, missing observability, no background jobs

### Next Steps

| Priority | Action | Effort | Impact |
|----------|--------|--------|--------|
| P0 | Fix mock interface type mismatches | 1 hour | Prevents runtime panics |
| P0 | Add rate limiting middleware | 4 hours | Critical security fix |
| P1 | Implement service call timeouts | 2 hours | Prevents cascading failures |
| P1 | Add proposal cleanup background job | 2 hours | Prevents database bloat |
| P2 | Add integration tests | 1-2 days | Improves confidence in changes |
| P2 | Add Prometheus metrics | 4 hours | Enables production monitoring |
| P3 | Fix Dockerfile to use non-root user | 30 mins | Security hardening |
| P3 | Create .env.example | 30 mins | Developer experience |

---

**Review Completed**: 2026-01-19  
**Reviewed By**: Architecture & Security Review (roo-man)  
**Verification Status**: PASS (per provided input)  
**Review Status**: CONDITIONAL PASS
