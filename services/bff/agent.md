# Developer Guide: BFF Service

GraphQL aggregation and caching strategies.

## 1. GraphQL Schemas

### Type Composition
```graphql
type Attraction @key(fields: "id") {
  id: ID!
  name: String!
  realTimeOccupancy: Int @external
  bookingAvailability: Boolean @external
}
```

## 2. Internal Communication

### Context Propagation
Inject the tenant ID into downstream gRPC/REST calls.

```go
func (c *Client) CallService(ctx context.Context) {
    tenantID := ctx.Value("tenant_id").(string)
    req.Header.Set("X-Tenant-ID", tenantID)
}
```

## 3. Caching (Redis)
- **Object Cache:** Cache the result of frequent queries (e.g., Destination Guides) with short TTL.
- **Config Cache:** Cache white-label settings from the Tenant Manager permanently until invalidated by an event.
