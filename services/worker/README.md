# Worker & Sync Service

Async task executor and background infrastructure manager.

## Responsibilities
- **Infrastructure Tasks:** Running SQL migrations on demand for new tenants.
- **Media Processing:** Image resizing, watermarking, and optimization.
- **Communication:** Dispatching Emails, SMS, and Push notifications.
- **CQRS Sync:** Maintaining read-only views in MongoDB.

## Data Management
- **Source of Truth:** None (Acts on other services' data).
- **Temporary State:** Redis for job status tracking and deduplication.

## Messaging (Event-Driven)
- **Publishes:**
    - `worker.task.completed`: Signals other services that an async job is done.
- **Consumes:**
    - `booking.created`: Sends notification.
    - `catalog.asset.updated`: Updates MongoDB.
    - `tenant.onboarding.started`: Runs `CREATE SCHEMA` and migrations.

## Standards & Protocols
- **Messaging:** RabbitMQ (AMQP) or NATS JetStream.
- **Serialization:** JSON or Protocol Buffers (ProtoBuf) for high-performance messaging.
- **Images:** WebP/AVIF for modern web optimization.
