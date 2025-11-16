# syntax=docker/dockerfile:1

# Build stage
FROM golang:1.25 AS builder

WORKDIR /usr/src/app

# Copy go.mod and go.sum first to leverage Docker cache
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -o /usr/src/app/bin/app ./cmd/main.go

# Runtime stage
FROM debian:bookworm-slim

WORKDIR /app

# Install runtime dependencies (postgresql client libraries)
RUN apt-get update && apt-get install -y libpq5 && rm -rf /var/lib/apt/lists/*

# Copy built binary
COPY --from=builder /usr/src/app/bin/app /app/app

# Copy config files
COPY deployment/cfg/config.yaml /app/deployment/cfg/config.yaml

EXPOSE 8080

CMD ["/app/app"]