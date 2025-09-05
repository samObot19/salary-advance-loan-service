# Multi-stage build for minimal image size
FROM golang:1.23-alpine AS builder

# Install git and ca-certificates for go mod download
RUN apk add --no-cache git ca-certificates tzdata

# Create non-root user for security
RUN adduser -D -s /bin/sh appuser

WORKDIR /app

# Copy go mod and sum files first for better layer caching
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build the binary with optimizations for minimal size
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o salary-advance-loan-service \
    ./cmd/server/main.go

# Final stage - minimal distroless image
FROM scratch

# Import from builder
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/passwd /etc/passwd

# Copy the binary
COPY --from=builder /app/salary-advance-loan-service /salary-advance-loan-service

# Use non-root user
USER appuser

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/salary-advance-loan-service", "-health-check"] || exit 1

# Run the binary
ENTRYPOINT ["/salary-advance-loan-service"]
