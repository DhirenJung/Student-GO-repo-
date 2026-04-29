# 1. Build Stage
FROM golang:1.22-alpine  AS builder

WORKDIR /app

# Copy go mod first (for caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy all code
COPY . .

# Build binary
RUN go build -o main .

# 2. Run Stage (small image)
FROM debian:bookworm-slim

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/main .

# Expose port
EXPOSE 8080

# Run app
CMD ["./main"]