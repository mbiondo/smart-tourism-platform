package middleware

import (
	"context"
	"net/http"
)

type contextKey string

const (
	TenantIDKey     contextKey = "tenant_id"
	TenantSchemaKey contextKey = "tenant_schema"
)

// TenantMiddleware extracts tenant information from headers and injects it into the context.
func TenantMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tenantID := r.Header.Get("X-Tenant-ID")
		tenantSchema := r.Header.Get("X-Tenant-Schema")

		if tenantID == "" {
			// In production, we might want to return 401 if tenant is missing for certain routes.
			next.ServeHTTP(w, r)
			return
		}

		ctx := context.WithValue(r.Context(), TenantIDKey, tenantID)
		ctx = context.WithValue(ctx, TenantSchemaKey, tenantSchema)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetTenantID helper to extract ID from context.
func GetTenantID(ctx context.Context) string {
	id, _ := ctx.Value(TenantIDKey).(string)
	return id
}
// GetTenantSchema helper to extract Schema from context.
func GetTenantSchema(ctx context.Context) string {
	schema, _ := ctx.Value(TenantSchemaKey).(string)
	return schema
}
