# Tenant Manager Service

The Tenant Manager is the administrative core of the platform, handling multi-tenant isolation and white-labeling.

## Responsibilities
- **Multi-Tenant Onboarding:** Managing the lifecycle of "Customers" (Cities, Agencies, Hotels).
- **White-Labeling:** Configuration of logos, themes, custom domains, and primary colors.
- **Subscription Management:** Controlling feature access based on plans.

## Data Management
- **Source of Truth:** PostgreSQL (`system` schema).
- **Entities:**
    - `Tenants`: ID, Slug, Name, Custom Domain, Schema Name, Status.
    - `WhiteLabelConfig`: Primary/Secondary colors, Logo URLs, Font families, Custom CSS links.
    - `Subscriptions`: Plan type, Expiration date, active features.

## Messaging (Event-Driven)
- **Publishes:**
    - `tenant.onboarding.started`: Triggers new schema creation in the DB.
    - `tenant.config.updated`: Notifies BFF and Frontends to refresh cache.
    - `tenant.status.changed`: Triggers access suspension in Auth service.
- **Consumes:** None (Primary source).

## Standards & Protocols
- **Storage:** PostgreSQL with isolated schemas.
- **API:** RESTful with JSON.
- **Validation:** Multi-tenant domain validation (CORS & Host headers).
