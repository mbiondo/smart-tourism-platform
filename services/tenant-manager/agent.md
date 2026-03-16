# Developer Guide: Tenant Manager Service

This guide defines the patterns for modeling, communication, and architecture for the Tenant Manager.

## 1. Domain Modeling (Hexagonal Architecture)

Always separate the **Domain Entity** (Business Logic) from the **Database Model** (GORM).

### Domain Entity (`internal/domain/tenant.go`)
```go
type Tenant struct {
    ID          uuid.UUID
    Name        string
    Slug        string
    Domain      string
    SchemaName  string
    Config      WhiteLabelConfig
}

type WhiteLabelConfig struct {
    PrimaryColor   string
    LogoURL        string
    BookingEnabled bool
}
```

### Database Model (`internal/repository/postgres/model.go`)
```go
type TenantModel struct {
    gorm.Model
    ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
    Name         string    `gorm:"size:255;not null"`
    Slug         string    `gorm:"size:100;uniqueIndex;not null"`
    Domain       string    `gorm:"size:255;uniqueIndex"`
    SchemaName   string    `gorm:"size:63;not null"`
    ThemeConfig  []byte    `gorm:"type:jsonb"`
}
```

## 2. Messaging (NATS/RabbitMQ)

### Publishing an Event
When a tenant is created, publish the `tenant.onboarding.started` event.

```go
func (s *TenantService) Create(ctx context.Context, t domain.Tenant) error {
    // 1. Save to DB
    // 2. Publish event
    event := events.TenantOnboardingEvent{
        TenantID:   t.ID,
        SchemaName: t.SchemaName,
    }
    return s.publisher.Publish("tenant.onboarding.started", event)
}
```

## 4. TDD & Testing Standards
- **Write the test first:** Define the expected behavior in `*.test.go` before implementation.
- **Mocking:** Use `testify/mock` or interfaces to isolate the service layer from the database.
- **Table-Driven Tests:** Preferred for testing multiple scenarios (success, validation error, DB error).

### Example Test
```go
func TestOnboardTenant(t *testing.T) {
    mockRepo := new(MockRepo)
    service := NewTenantService(mockRepo, mockSM)
    
    // Define behavior
    mockRepo.On("Create", mock.Anything).Return(nil)
    
    // Execute
    res, err := service.OnboardTenant(ctx, tenant)
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, res)
}
```
