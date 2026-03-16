# Skill: Go Microservices (Hexagonal Architecture)

This guide defines how to build and maintain microservices within the Smart Tourism Platform.

## 1. Domain Entities (`/internal/domain`)
- Define "Pure" Go structs without database or JSON tags if possible (use mapper for those).
- Interface definitions for Repositories and Services.

## 2. Business Logic (`/internal/service`)
- All business rules must reside here.
- Depends on Repository interfaces, not implementations.

## 3. Data Integrity & Concurrency
- **Transaction Management:** Use closure-based transactions to ensure atomic operations.
- **Context:** Always pass `context.Context` to handle cancellation and deadlines.
- **Locking:** Use Redis-based distributed locks for critical sections (e.g., booking availability).

## 4. Dependencies
- **ORM:** GORM for Postgres.
- **API Framework:** Gin (High-performance router).
- **Validation:** `go-playground/validator`.
- **Logging:** `uber-go/zap` (Structured logging).

## 5. Development Workflow
1. Define Domain Entities and Interfaces.
2. Implement Repository (Postgres/Mongo).
3. Implement Service Logic.
4. Expose via API/Middeware.
5. Unit test Service logic using mocks.
