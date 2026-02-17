package main

import (
	"log"

	"github.com/Derikklok/go-api-gateway-cloud/internal/cache"
	"github.com/Derikklok/go-api-gateway-cloud/internal/config"
	"github.com/Derikklok/go-api-gateway-cloud/internal/middleware"
	"github.com/Derikklok/go-api-gateway-cloud/internal/proxy"
	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Initialize Redis
	_ = cache.NewRedisClient(cfg) // We have the client ready for future caching logic

	// 3. Setup Gin
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())

	// 4. Define Routes and Dynamic Proxying
	v1 := r.Group("/api/v1")
	{
		v1.Any("/users/*proxyPath", proxy.ProxyHandler(cfg.Services["users"]))
		v1.Any("/orders/*proxyPath", proxy.ProxyHandler(cfg.Services["orders"]))
		v1.Any("/products/*proxyPath", proxy.ProxyHandler(cfg.Services["products"]))
		v1.Any("/fleet/*proxyPath", proxy.ProxyHandler(cfg.Services["fleet"]))
	}

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "UP",
		})
	})

	log.Printf("API Gateway starting on %s", cfg.GatewayPort)
	if err := r.Run(cfg.GatewayPort); err != nil {
		log.Fatal(err)
	}
}
