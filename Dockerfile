# Multi-stage build
FROM golang:1.25-alpine AS builder

WORKDIR /build

# Install dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o ipfs-key .

# Final stage
FROM alpine:latest

WORKDIR /app

# Install ca-certificates for HTTPS support
RUN apk add --no-cache ca-certificates

# Copy binary from builder
COPY --from=builder /build/ipfs-key .

# Make binary executable
RUN chmod +x ipfs-key

# Set entrypoint
ENTRYPOINT ["./ipfs-key"]

# Default command
CMD ["--help"]
