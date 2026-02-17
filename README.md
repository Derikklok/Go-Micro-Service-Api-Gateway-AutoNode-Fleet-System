# 🚀 Production-Grade Go Cloud API Gateway

A high-performance, resilient, and observable API Gateway built with **Go** and **Gin**. This system is engineered for microservice orchestration, providing a secure and scalable entrance to your backend ecosystem.

## 🏗️ Production Architecture

The gateway is built on the principle of **Defensive Proxying**, ensuring that your microservices are never directly exposed and are protected from traffic spikes and backend failures.

### System Workflow (Mermaid)
```mermaid
graph TD
    Client[Client Request] --> Gin[Gin Router :9000]
    
    subgraph "Protective Layers"
        Gin --> Logger[Structured Zap Logger]
        Logger --> RateLimit[Redis Rate Limiter]
        RateLimit --> Recovery[Panic Recovery]
    end

    subgraph "Resilience Engine"
        Recovery --> Proxy[Reverse Proxy Manager]
        Proxy --> CB{Circuit Breaker}
        CB -- Open/Fail --> Error[503 Service Unavailable]
        CB -- Closed/Pass --> Pool[Optimized Connection Pool]
    end

    subgraph "External Systems"
        Pool --> Fleet[Fleet Service :8080]
        Pool --> Users[Users Service :8081]
        Pool --> Orders[Orders Service :8082]
        RateLimit -.-> Redis[(Redis Store)]
    end
```

---

## ⚡ Production Features

- **🛡️ Resilience**: Integrated **Circuit Breakers** (Sony Gobreaker) to prevent cascading failures when backends are unstable.
- **🚦 Traffic Control**: **Redis-based Rate Limiting** to protect against DDoS and API abuse (Default: 100 req/min).
- **📊 Observability**: High-performance **Structured JSON Logging** using `uber-go/zap` for seamless integration with ELK/Datadog.
- **🛑 Graceful Shutdown**: Listens for OS signals to finish in-flight requests before exiting, ensuring zero-downtime deployments.
- **🏎️ Performance**: 
    - **Connection Pooling**: Reuses TCP/TLS connections to minimize handshake overhead.
    - **Zero-Allocation Proxying**: Thread-safe reverse proxy reuse.
    - **Gin Release Mode**: Optimized routing engine for production environments.

---

## 🛠️ Technology Stack

| Component | Technology |
| :--- | :--- |
| **Language** | Go (1.25+) |
| **Web Framework** | [Gin Gonic](https://github.com/gin-gonic/gin) |
| **Cache/Rate Limit** | [Redis](https://github.com/redis/go-redis) |
| **Logging** | [Uber Zap](https://github.com/uber-go/zap) |
| **Circuit Breaker** | [Gobreaker](https://github.com/sony/gobreaker) |
| **Config** | [godotenv](https://github.com/joho/godotenv) |

---

## 🚀 Deployment Guide

### 1. Configuration (`.env`)
```bash
# Redis
REDIS_ADDR=your-production-redis:11001
REDIS_USER=default
REDIS_PASSWORD=your-secure-password
REDIS_DB=0

# Gateway Settings
GATEWAY_PORT=:9000
GIN_MODE=release    # CRITICAL: Set to 'release' for production

# Backend Microservices
SERVICE_FLEET_URL=http://fleet-service:8080
SERVICE_USERS_URL=http://users-service:8081
SERVICE_ORDERS_URL=http://orders-service:8082
```

### 2. Docker Deployment (Recommended)
The project includes a multi-stage `Dockerfile` that produces a minimal static binary (~20MB).

```bash
# Using Docker Compose
docker-compose up -d --build

# Using Docker Directly
docker build -t api-gateway-prod .
docker run -p 9000:9000 --env-file .env api-gateway-prod
```

### 3. Build from Source
```bash
go mod tidy
go build -o build/program.exe ./cmd/main.go
./build/program.exe
```

---

## 🧪 Testing and Monitoring

### Health Inspection
- **Endpoint**: `GET http://localhost:9000/health`
- **Behavior**: On startup, the gateway performs a **parallel sweep** check of all backends and logs their status.

### Log Output (JSON)
Logs are structured for machine reading:
```json
{"level":"info","ts":1708151234.123,"msg":"/api/v1/fleet/vehicles","status":200,"method":"GET","path":"/api/v1/fleet/vehicles","ip":"127.0.0.1","latency":"0.015s"}
```

---

## 🛤️ Roadmap
- [ ] **JWT Authentication**: Token validation at the edge.
- [ ] **Request Transformation**: Header manipulation and body mapping.
- [ ] **Prometheus Metrics**: Exporting latency and error rates for Grafana.

---

## 📄 License
Internal Production Grade API Gateway.
