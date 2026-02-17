# Build stage
FROM golang:1.25-alpine AS builder

# Install necessary build tools
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy dependency files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application
# CGO_ENABLED=0 ensures a static binary for the lightweight alpine image
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/api-gateway ./cmd/main.go

# Final stage
FROM alpine:latest

# Install ca-certificates for secure connections (Redis/HTTPS)
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from the builder stage
COPY --from=builder /app/api-gateway .

# Copy the .env file (if you want it included in the image)
# Note: In production, it's better to use Docker environment variables or secrets
COPY .env .

# Expose the gateway port
EXPOSE 9000

# Run the application
CMD ["./api-gateway"]
