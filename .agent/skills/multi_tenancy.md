# Skill: Multi-Tenancy (PostgreSQL Schema Isolation)

This guide defines the database strategy for multi-tenant isolation.

## 1. Schema Strategy
- **Shared Cluster:** All tenants live in the same DB instance for cost-efficiency.
- **Isolation Level:** Schema-level (`CREATE SCHEMA tenant_X`).
- **Global Data:** The `public` or `system` schema contains global tables (tenants, subscription plans, global settings).

## 2. Dynamic Schema Routing
- The Go middleware must set the `search_path` dynamically per request.
- **SQL Example:** `SET search_path TO tenant_madrid, public;`
- **GORM Hook:** Use a database resolver or a custom scope to ensure queries are targeted.

## 3. Provisioning Workflow
1. Create tenant record in `system.tenants`.
2. Generate unique schema name (e.g., `t_<uuid>`).
3. Execute DDL: `CREATE SCHEMA t_<uuid>;`.
4. Run standard migrations on the new schema.
5. Seed initial required data (e.g., default roles).

## 4. Maintenance & Migrations
- Use `golang-migrate` with a loop over all active tenant schemas.
- Backup strategy should allow per-tenant restoration if needed.
