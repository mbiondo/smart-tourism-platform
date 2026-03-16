# Architecture Specification: Smart Tourism Platform

This document restores the detailed technical specifications for the core microservices.

## 1. Go Microservice Boilerplate
All services follow a **Hexagonal Architecture**.
- **/cmd/api**: Entry point.
- **/internal/domain**: Entities and business logic.
- **/internal/service**: Application services.
- **/internal/repository**: Persistence implementations.
- **/internal/middleware**: Tenant injection and Auth.
- **/pkg**: Shared utilities (logging, db, telemetry).

## 2. Core Services Detail

### A. Tenant Manager
- **Role:** Master of all tenancies and white-label configs.
- **Database:** "System" schema in PostgreSQL.
- **Key Flow:** Tenant Creation -> Trigger Schema Provisioning -> Cache in Redis.

### B. Catalog & Smart City Service
- **Role:** Inventory management (attractions, tours) and real-time city data.
- **Interoperability:** NGSI-LD & Schema.org.
- **Storage:** PostgreSQL (Transactional/Spatial) + MongoDB (Read-optimized views).
- **Integration:** Bridge to FIWARE Context Brokers.

### C. Booking & Transaction Service
- **Role:** Reservation engine and coordination with payment gateways.
- **Concurrency:** Uses Redis for high-concurrency availability locks.
- **Logic:** State-machine based booking lifecycle (Pending -> Paid -> Confirmed).

### D. Auth Service
- **Role:** Centralized Identity Provider.
- **Tech:** OAuth2/OIDC, JWT with tenant claims.
- **RBAC:** Multi-tenant role-based access control.

### E. Worker & Sync Service
- **Role:** Background tasks and data synchronization.
- **Queue:** RabbitMQ or NATS.
- **Tasks:** Image optimization, notification dispatch, MongoDB view updates.

## 3. Frontend & BFF
- **BFF (Go):** GraphQL API aggregating microservice data.
- **Astro:** Public SEO pages (Destinations, Guides).
- **Next.js:** Private dashboards and booking management.
