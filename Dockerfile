# Build stage
FROM golang:1.27-alpine AS builder

# Install dependencies
RUN apk add --no-cache git ca-certificates tzdata protobuf
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12 && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Generate the gRPC code (api/proto/pb is not in git)
RUN mkdir -p api/proto/pb && \
    protoc --go_out=api/proto/pb --go_opt=paths=source_relative \
           --go-grpc_out=api/proto/pb --go-grpc_opt=paths=source_relative \
           -I api/proto api/proto/*.proto

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.Version=${VERSION:-1.0.0}" \
    -o /app/arcana-cloud-go \
    ./cmd/server

# Runtime stage
FROM alpine:3.25

# Install runtime dependencies and create non-root user
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -g 10001 arcana \
    && adduser -u 10001 -G arcana -s /bin/sh -D arcana

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/arcana-cloud-go .

# Copy config files
COPY --from=builder /app/config ./config

# Create plugins directory
RUN mkdir -p /app/plugins && chown -R arcana:arcana /app

# Switch to non-root user
USER 10001:10001

# Expose ports
EXPOSE 8080 9090

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
ENTRYPOINT ["/app/arcana-cloud-go"]
