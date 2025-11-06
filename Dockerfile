# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o hanuman-server ./cmd/server
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o hanuman ./cmd/hanuman

# Runtime stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates sqlite

# Create non-root user
RUN adduser -D -s /bin/sh hanuman

# Set working directory
WORKDIR /home/hanuman

# Copy binaries from builder stage
COPY --from=builder /app/hanuman-server .
COPY --from=builder /app/hanuman .
COPY --from=builder /app/configs ./configs

# Create volume for data
RUN mkdir -p .hanuman-recon/{scans,logs,exports,temp}
RUN chown -R hanuman:hanuman .hanuman-recon

# Switch to non-root user
USER hanuman

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the server
CMD ["./hanuman-server"]