# Developer Guide: Auth Service

Identity and Security standards.

## 1. Multi-Tenant Authorization

### JWT Claims
Tokens must include the `tenant_id` to allow schema-routing.

```go
type Claims struct {
    jwt.StandardClaims
    TenantID string   `json:"tid"`
    Roles    []string `json:"roles"`
    UserID   string   `json:"uid"`
}
```

## 2. Messaging

### User Events
Publish events for profile synchronization.

```go
func (s *AuthService) Register(ctx context.Context, u domain.User) {
    // ...
    s.publisher.Publish("user.created", events.UserCreated{
        UserID:   u.ID,
        Email:    u.Email,
        TenantID: u.TenantID,
    })
}
```

## 3. Security Standards
- **Token Signing:** Use RS256 with rotating keys from Vault.
- **Storage:** Sensitive data (hashes) must never leave the domain layer.
- **RBAC:** Implement a middleware that checks `Claims.Roles` against required permissions.
