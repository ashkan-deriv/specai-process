# Workspace Preferences

This file contains overarching preferences for this workspace that persist across project resets.

## Technology Stack Preferences

### Backend Development
**Preferred Language**: Go
**Rationale**: Modern, performant, excellent concurrency support, strong typing

**Preferred Web Framework**: 
- For APIs: Gin
- For GraphQL: gqlgen (if needed)
**Rationale**: Lightweight, fast, idiomatic Go

### Database Preferences
**Preferred Relational Database**: PostgreSQL
**Rationale**: Robust, feature-rich, excellent JSON support, proven scalability

**Preferred Cache**: Redis
**Rationale**: Fast, versatile, supports pub/sub

**Preferred Message Queue**: RabbitMQ
**Rationale**: Reliable, feature-rich, good management tools

### Frontend Development
**Preferred Framework**: Flutter
**Rationale**: Cross-platform mobile and web development, single codebase

**Preferred State Management**: Riverpod / Provider
**Rationale**: Modern Flutter state management solutions

**Preferred UI Approach**: Material Design 3
**Rationale**: Native Flutter support, consistent cross-platform look

### DevOps & Infrastructure
**Containerization**: Docker
**Orchestration**: Docker Compose (dev) / Kubernetes (production)
**CI/CD**: GitHub Actions
**Cloud Provider**: AWS

## API Design Preferences

**API Style**: REST
**API Documentation**: OpenAPI 3.0 / Swagger
**Authentication**: JWT with refresh tokens
**Rate Limiting**: Token bucket algorithm
**Versioning Strategy**: URL path versioning (v1, v2)

## Security Preferences

**Password Hashing**: Argon2id
**Encryption**: AES-256-GCM
**TLS Version**: 1.3 minimum
**CORS Policy**: Strict, whitelist-based

## Code Quality Preferences

**Testing Coverage Target**: 70% minimum
**Linting**: Language-specific strict rules (golangci-lint for Go, flutter_lints for Flutter)
**Code Formatting**: gofmt for Go, dart format for Flutter
**Documentation**: Inline comments + README + API docs
**Git Strategy**: Feature branches with PR reviews

## Architecture Preferences

**Service Architecture Style**:
- Simple (0-3 complexity): Monolith
- Standard (4-7 complexity): Modular monolith
- Complex (8-10 complexity): Microservices

**Data Architecture**:
- Single source of truth per domain
- Event sourcing for audit-critical data
- CQRS when read/write patterns differ significantly

**Communication Patterns**:
- Synchronous: REST for request-response
- Asynchronous: Events/queues for decoupling

## Performance Preferences

**Response Time Target**: < 200ms p95
**Database Query Optimization**: Explain analyze all queries
**Caching Strategy**: Cache-aside pattern
**CDN Usage**: For all static assets

## Naming Conventions

**Services**: Single lowercase words (e.g., auth, trading, market)
**APIs**: RESTful resource naming (/users, /orders)
**Database**: snake_case for tables and columns
**Code**: Language-specific conventions (Go: camelCase, Flutter: camelCase)

## Development Workflow Preferences

**PR Size**: < 400 lines of code changes
**Review Requirements**: At least 1 reviewer
**Deployment Strategy**: Blue-green deployments
**Feature Flags**: For gradual rollouts

---

## Usage Notes

These preferences serve as defaults for all projects in this workspace. They can be overridden at the phase level when needed (in `workspace/output/{phase}/preferences.md`).

The precedence order is: Phase > Workspace
