package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	RedisAddr     string
	RedisUser     string
	RedisPassword string
	RedisDB       int
	GatewayPort   string
	Services      map[string]string
}

func LoadConfig() *Config {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	return &Config{
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisUser:     getEnv("REDIS_USER", "default"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       0, // Default to 0
		GatewayPort:   getEnv("GATEWAY_PORT", ":9000"),
		Services: map[string]string{
			"users":    getEnv("SERVICE_USERS_URL", "http://localhost:8081"),
			"orders":   getEnv("SERVICE_ORDERS_URL", "http://localhost:8082"),
			"products": getEnv("SERVICE_PRODUCTS_URL", "http://localhost:8083"),
			"fleet":    getEnv("SERVICE_FLEET_URL", "http://localhost:8080"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
