package middleware

import (
	"log"
	"net/http"

	"github.com/Derikklok/go-api-gateway-cloud/internal/cache"
	"github.com/gin-gonic/gin"
	"github.com/ulule/limiter/v3"
	mgin "github.com/ulule/limiter/v3/drivers/middleware/gin"
	sredis "github.com/ulule/limiter/v3/drivers/store/redis"
)

func RateLimiter(redisClient *cache.RedisClient) gin.HandlerFunc {
	// Define the rate: 100 requests per minute
	rate, err := limiter.NewRateFromFormatted("100-M")
	if err != nil {
		log.Fatal(err)
	}

	// Create a redis store
	store, err := sredis.NewStoreWithOptions(redisClient.Client, limiter.StoreOptions{
		Prefix: "limiter_gateway",
	})
	if err != nil {
		log.Fatal(err)
	}

	// Create a new instance of the limiter
	instance := limiter.New(store, rate)

	return mgin.NewMiddleware(instance, mgin.WithLimitReachedHandler(func(c *gin.Context) {
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error": "Rate limit exceeded. Try again later.",
		})
	}))
}
