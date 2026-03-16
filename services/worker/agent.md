# Developer Guide: Worker Service

Patterns for async task execution.

## 1. Task Handling

### Job Idempotency
Ensure tasks can be retried without side effects.

```go
func (w *Worker) ProcessOnboarding(msg *nats.Msg) {
    var ev events.TenantOnboarding
    // ...
    // Check if schema already exists before running migrations
    if !w.db.SchemaExists(ev.SchemaName) {
        w.db.CreateSchema(ev.SchemaName)
        w.db.RunMigrations(ev.SchemaName)
    }
}
```

## 2. Integration Patterns

### CQRS Sync
Subscribe to catalog updates and refresh the MongoDB view.

```go
func (w *Worker) SyncCatalog(msg *nats.Msg) {
    // Fetch latest source data from Postgres
    // Transform to NGSI-LD
    // Upsert to MongoDB
}
```

## 3. Standards
- **Dead Letter Queues (DLQ):** Failed tasks must be moved to a DLQ after 3 retries.
- **Timeout:** Every task must have a hard context timeout (e.g., 2 minutes).
- **Graceful Shutdown:** Listen for SIGTERM and finish processed jobs before exiting.
