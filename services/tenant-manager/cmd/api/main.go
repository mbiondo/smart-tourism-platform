package main

import (
	"log"
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/user/smart-tourism-platform/pkg/middleware"
	"github.com/user/smart-tourism-platform/pkg/response"
)

func main() {
	r := gin.Default()

	// Apply global middlewares
	r.Use(gin.WrapH(middleware.TenantMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))))

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, response.NewSuccessResponse("Tenant Manager is up and running"))
	})

	// V1 Routes
	v1 := r.Group("/v1")
	{
		v1.GET("/config", getTenantConfig)
	}

	log.Println("Starting Tenant Manager on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func getTenantConfig(c *gin.Context) {
	// In a real scenario, we'd fetch this from the DB using the tenant domain/ID
	c.JSON(http.StatusOK, response.NewSuccessResponse(map[string]interface{}{
		"primaryColor": "#1A73E8",
		"logoUrl": "https://example.com/logo.png",
	}))
}
