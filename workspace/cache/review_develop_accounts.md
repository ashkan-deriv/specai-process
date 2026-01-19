# Architecture & Security Review: accounts

## Executive Summary

The accounts service implementation demonstrates solid engineering practices with a clean layered architecture, comprehensive input validation, and robust transaction handling. The verification phase confirmed functional correctness, and this review focuses on production readiness beyond requirements.

**Overall Assessment**: The service is well-implemented with strong foundations. Key areas requiring attention before production deployment include missing authentication (by V1 design), absence of request timeouts, and lack of explicit metrics. The security posture is acceptable for V1 given the deployment-level access control assumption, but several hardening measures are recommended.

---

## Security Findings

| Severity | File:Line | Issue | Fix |
|----------|-----------|-------|-----|
| High | [`handlers/handlers.go`](workspace/code/accounts/handlers/handlers.go:34) | No authentication middleware - any caller can access any account | Add JWT validation middleware or API key authentication before production. Current design assumes deployment-level access control which is fragile |
| Medium | [`service/service.go:259-263`](workspace/code/accounts/service/service.go:259) | Financial amounts logged in plaintext | Mask or omit balance/amount values in logs: `Str("amount", "[REDACTED]")` or use a custom logger wrapper for sensitive fields |
| Medium | [`cmd/accounts/main.go:58-64`](workspace/code/accounts/cmd/accounts/main.go:58) | No request timeout configuration | Add `ReadHeaderTimeout` to prevent Slowloris attacks: `ReadHeaderTimeout: 5 * time.Second` |
| Medium | [`handlers/handlers.go:34-46`](workspace/code/accounts/handlers/handlers.go:34) | No rate limiting on endpoints | Implement per-endpoint rate limiting as specified in API spec using Gin middleware (e.g., `golang.org/x/time/rate`) |
| Low | [`handlers/handlers.go:34-46`](workspace/code/accounts/handlers/handlers.go:34) | No security headers configured | Add security middleware: X-Content-Type-Options, X-Frame-Options, Strict-Transport-Security headers |
| Low | [`service/service.go:134`](workspace/code/accounts/service/service.go:134) | Deterministic retry backoff pattern | Add jitter to prevent thundering herd: `time.Duration(10<<attempt + rand.Intn(5)) * time.Millisecond` |

---

## Architectural Concerns

| Severity | Component | Issue | Recommendation |
|----------|-----------|-------|----------------|
| High | [`repository/repository.go`](workspace/code/accounts/repository/repository.go:1) | No query timeout context - long-running queries can hold connections indefinitely | Wrap all database operations with context timeout: `ctx, cancel := context.WithTimeout(ctx, 5*time.Second)` |
| Medium | [`cmd/accounts/main.go`](workspace/code/accounts/cmd/accounts/main.go:1) | Health endpoint is liveness only, no readiness probe | Add `/ready` endpoint that verifies database connection pool is healthy and migrations are complete |
| Medium | Service layer | No explicit metrics collection | Add Prometheus metrics for request counts, latencies, error rates, and database connection pool stats using `prometheus/client_golang` |
| Low | [`handlers/handlers.go:25`](workspace/code/accounts/handlers/handlers.go:25) | Handler has direct DB dependency for health check | Consider injecting a HealthChecker interface instead of raw DB to improve testability |
| Low | [`service/service.go:19`](workspace/code/accounts/service/service.go:19) | MaxAmount is a package variable, not configurable | Move to configuration to allow environment-specific limits without code changes |

---

## Code Quality Issues

| Severity | File:Line | Issue | Improvement |
|----------|-----------|-------|-------------|
| Low | [`service/service.go:197-339`](workspace/code/accounts/service/service.go:197) | Deposit, Withdraw, DebitAccount, CreditAccount have similar patterns | Consider extracting common transaction logic into a generic `executeBalanceChange(txType, validate func)` method to reduce duplication |
| Low | [`handlers/dto.go:12`](workspace/code/accounts/handlers/dto.go:12) | Currency binding only validates `len=3`, uppercase validation happens in service | Add `uppercase` binding tag or custom validator for consistency at boundary |
| Low | [`repository/repository.go:73-153`](workspace/code/accounts/repository/repository.go:73) | SQL queries inline in methods | Extract to `queries.go` constants as per service specification for maintainability |
| Low | [`tests/service_test.go:98`](workspace/code/accounts/tests/service_test.go:98) | Invalid currency test for "lowercase" passes "usd" which gets uppercased and validated | The test case name is misleading - service actually uppercases input. Test description should reflect actual behavior |

---

## Best Practices Violations

| Area | Current Practice | Recommended Practice | Priority |
|------|-----------------|---------------------|----------|
| Migration Execution | Migrations exist but are never executed at startup | Implement golang-migrate/migrate runner respecting `ENABLE_MIGRATIONS` config flag | High |
| Test Coverage | Only service layer tests (16 tests) | Add handler tests (HTTP request/response), repository tests (sqlmock), and integration tests | Medium |
| Request Tracing | No distributed tracing | Add OpenTelemetry or similar for request tracing across service calls | Medium |
| Dependency Audit | Dependencies pinned but not audited | Add `go mod audit` or `govulncheck` to CI pipeline to detect vulnerable dependencies | Medium |
| API Versioning | Hardcoded `/v1` prefix | Make version prefix configurable for easier API versioning in future | Low |

---

## Positive Findings

The implementation demonstrates excellent financial transaction handling with SERIALIZABLE isolation, proper idempotency via UUID reference keys, and comprehensive domain error definitions. The graceful shutdown implementation with 30-second timeout and connection pool configuration show production awareness. The database schema includes appropriate constraints (CHECK, UNIQUE INDEX) providing defense-in-depth for data integrity.

---

## Top 5 Priority Actions

1. **Implement request context timeouts** - Add 5-second timeout to all database operations to prevent connection pool exhaustion from slow queries
2. **Execute migrations on startup** - Implement the migration runner using golang-migrate as specified in service.md; service currently starts without running migrations
3. **Add rate limiting middleware** - Implement per-endpoint rate limits as specified in API documentation to prevent abuse
4. **Mask sensitive data in logs** - Remove or mask balance/amount values from INFO-level logs to comply with financial data handling practices
5. **Add query timeout wrapper** - Create a helper function that wraps context with timeout for all repository operations

---

## Conclusion

- **Review Status**: PASS
- **Production Readiness**: CONDITIONAL - Address High priority items (migration execution, request timeouts) before deployment
- **Security Posture**: NEEDS_ATTENTION - V1 design accepts no authentication, but add rate limiting and security headers before production
- **Technical Debt Assessment**: LOW - Code is clean with minor refactoring opportunities

### Next Steps

1. Implement migration execution logic in [`main.go`](workspace/code/accounts/cmd/accounts/main.go) startup sequence
2. Add context timeouts to repository layer
3. Configure rate limiting middleware for all public endpoints
4. Add security headers middleware
5. Extend test coverage with handler and repository tests
6. Add Prometheus metrics endpoint and instrumentation

---

*Review Date: 2026-01-19*  
*Verification Status Referenced: PASS*  
*Service: accounts (SVC-AC-K3M)*
