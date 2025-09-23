# Build stage
FROM golang:1.21-alpine AS builder

# Install git, ca-certificates, and make
RUN apk add --no-cache git ca-certificates make

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Run tests to ensure code quality
RUN make test

# Build the application with optimizations
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-s -w" -o pago ./cmd/example

# Final stage
FROM alpine:latest

# Install ca-certificates and curl for health checks
RUN apk --no-cache add ca-certificates curl

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Set working directory
WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/pago .

# Copy example environment file for reference
COPY --from=builder /app/env.example .

# Create directories for logs and config
RUN mkdir -p /app/logs /app/config && \
    chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:8080/health || exit 1

# Add labels for better container management
LABEL maintainer="Juan Scarton <jscarton@example.com>"
LABEL description="Postgres API to GO - REST API for PostgreSQL databases"
LABEL version="latest"
LABEL org.opencontainers.image.title="Pago"
LABEL org.opencontainers.image.description="Postgres API to GO - REST API for PostgreSQL databases"
LABEL org.opencontainers.image.url="https://github.com/jscarton/pago"
LABEL org.opencontainers.image.source="https://github.com/jscarton/pago"

# Run the application
CMD ["./pago"]
