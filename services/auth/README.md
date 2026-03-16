# Auth Service

The centralized security and identity backbone of the platform.

## Responsibilities
- **Identity Management:** User registration, login, and Social Auth.
- **Token Management:** Issuing and revoking JWTs.
- **Multi-Tenant RBAC:** Managing roles per tenant (Admin, Contributor, Guest).

## Data Management
- **Source of Truth:** PostgreSQL (`system` schema for global users, `tenant` schema for local roles).
- **Entities:**
    - `Users`: Email, Hash, Profile, GlobalStatus.
    - `Roles`: Name, Permissions (JSONB).
    - `Sessions`: UserID, TenantID, Device, Expiry.

## Messaging (Event-Driven)
- **Publishes:**
    - `user.created`: Triggers welcome email and analytics tracking.
    - `security.alert`: Notifies operations of suspicious login attempts.
- **Consumes:**
    - `tenant.created`: Sets up default admin roles for the new tenant.
    - `tenant.status.changed`: Disables logins for suspended tenants.

## Standards & Protocols
- **Auth:** OAuth2 and OpenID Connect (OIDC).
- **Tokens:** JWT (JSON Web Tokens) with asymmetric signing (RS256).
- **Hashing:** Argon2id or BCrypt.
