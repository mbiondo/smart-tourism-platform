# Smart Tourism Platform

High-concurrency, multi-tenant smart tourism platform.

### Key Principles

- **Multitenancy Layer:** Shared code for schema isolation.
- **TDD Enforcement:** No features are added without automated tests (Unit & Integration).

## Project Structure

- `docs/`: Technical documentation and planning summary.
- `.agent/`: Project rules and skill guides for the assistant.
- `services/`: Core microservices implementations.
- `cmd/`: Service entry points (if applicable at root level).
- `internal/`: Shared business logic, domains, and repositories.
- `pkg/`: Shared utilities.
- `api/`: API definitions (OpenAPI/GraphQL).
- `web/`: Frontend (Astro/Next.js).
- `mobile/`: Mobile application.

## Key Documentation

- [Planning Summary](docs/recovered_summary.md)
- [Architecture Specification](docs/architecture_spec.md)
- [Project Rules](.agent/project_rules.md)
