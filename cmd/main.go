package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Derikklok/go-api-gateway-cloud/internal/cache"
	"github.com/Derikklok/go-api-gateway-cloud/internal/config"
	"github.com/Derikklok/go-api-gateway-cloud/internal/middleware"
	"github.com/Derikklok/go-api-gateway-cloud/internal/proxy"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// 1. Initialize Structured Logger
	middleware.InitLogger()
	defer middleware.Logger.Sync()

	// 2. Load Configuration
	cfg := config.LoadConfig()

	// 3. Set Gin Mode
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 4. Initialize Redis
	rdb := cache.NewRedisClient(cfg)

	// 5. Parallel Health Checks
	checkBackendHealth(cfg.Services)

	// 6. Setup Gin Router
	r := gin.New()

	// Industry Standard Middlewares
	r.Use(middleware.GinZapLogger())   // Structured logging
	r.Use(gin.Recovery())              // Panic recovery
	r.Use(middleware.RateLimiter(rdb)) // Protective Rate Limiting

	// 7. Define Routes
	v1 := r.Group("/api/v1")
	{
		v1.Any("/users/*proxyPath", proxy.ProxyHandler(cfg.Services["users"]))
		v1.Any("/orders/*proxyPath", proxy.ProxyHandler(cfg.Services["orders"]))
		v1.Any("/products/*proxyPath", proxy.ProxyHandler(cfg.Services["products"]))
		v1.Any("/fleet/*proxyPath", proxy.ProxyHandler(cfg.Services["fleet"]))
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "UP", "timestamp": time.Now().Format(time.RFC3339)})
	})

	// 8. Graceful Shutdown Implementation
	srv := &http.Server{
		Addr:    cfg.GatewayPort,
		Handler: r,
	}

	// Initializing the server in a goroutine so that it won't block the graceful shutdown handling below
	go func() {
		middleware.Logger.Info("API Gateway starting", zap.String("port", cfg.GatewayPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			middleware.Logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with a timeout of 5 seconds.
	quit := make(chan os.Signal, 1)
	// kill (no param) default send syscall.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is syscall.SIGKILL but can't be caught, so no need to add it
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	middleware.Logger.Info("Shutting down server...")

	// The context is used to inform the server it has 5 seconds to finish its current requests
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		middleware.Logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	middleware.Logger.Info("Server exiting")
}

func checkBackendHealth(services map[string]string) {
	var wg sync.WaitGroup
	client := &http.Client{Timeout: 2 * time.Second}

	for name, url := range services {
		wg.Add(1)
		go func(n, u string) {
			defer wg.Done()
			resp, err := client.Get(u)
			if err != nil {
				middleware.Logger.Warn("Service health check failed", zap.String("service", n), zap.Error(err))
				return
			}
			defer resp.Body.Close()
			middleware.Logger.Info("Service health check", zap.String("service", n), zap.Int("status", resp.StatusCode))
		}(name, url)
	}
	wg.Wait()
}
