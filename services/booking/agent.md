# Developer Guide: Booking Service

Patterns for high-concurrency reservation management.

## 1. Concurrency & Locking

### Availability Lock (Redis)
Before creating a booking, acquire a lock for the asset/date.

```go
func (s *BookingService) Book(ctx context.Context, req domain.BookingRequest) error {
    lockKey := fmt.Sprintf("lock:asset:%s:%s", req.AssetID, req.Date)
    ok, err := s.redis.SetNX(ctx, lockKey, "locked", time.Second*5).Result()
    if !ok || err != nil {
        return ErrAssetBusy
    }
    defer s.redis.Del(ctx, lockKey)
    
    // Realize transaction...
}
```

## 2. Messaging

### Saga Pattern (Distributed Transaction)
```go
func (s *BookingService) ConfirmPayment(ctx context.Context, bookingID string) {
    // 1. Update status to PAID
    // 2. Publish booking.confirmed
    s.publisher.Publish("booking.confirmed", events.BookingConfirmed{
        BookingID: bookingID,
        AssetID:   assetID,
    })
}
```

## 3. Domain Logic
- **State Machine:** Use a strict state machine for `BookingStatus` (Requested -> PendingPayment -> Confirmed -> Cancelled).
- **Timezones:** All timestamps must be in **UTC**.
- **Prices:** Use `int64` (cents) for monetary values to avoid float precision issues.
