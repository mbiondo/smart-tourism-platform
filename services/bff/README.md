# BFF (Backend for Frontend)

Unified API gateway using GraphQL to serve diverse client applications.

## Responsibilities
- **Aggregation:** Fetching data from multiple microservices in one round-trip.
- **Optimization:** Filtering fields to match UI requirements (No over-fetching).
- **Security Proxy:** Validating JWTs and injecting the `tenant_id` into internal headers.

## Data Management
- **State:** Stateless.
- **Cache:** Redis for GraphQL query result caching.

## Messaging (Event-Driven)
- **Publishes:** None (Sync request/response).
- **Consumes:**
    - `tenant.config.updated`: Invalidates configuration cache.

## Standards & Protocols
- **API:** GraphQL with Apollo/Federation specs.
- **Internal:** gRPC or REST (JSON) to communicate with downstream services.
- **Auth:** Propagates Context with `X-Tenant-ID`.
