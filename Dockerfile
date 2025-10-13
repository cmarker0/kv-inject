# Stage 1: Build the Go binary using Makefile
FROM golang:1.25-alpine AS builder

# Install make
RUN apk add --no-cache make

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code and Makefile
COPY *.go ./
COPY Makefile ./

# Build Linux amd64 binary using Makefile
RUN make linux-amd64

# Stage 2: Create minimal runtime image
FROM scratch

# Copy CA certificates for HTTPS connections to Azure Key Vault
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the binary from dist directory
COPY --from=builder /build/dist/kv-inject-linux-amd64 /kv-inject

# Set the entrypoint
ENTRYPOINT ["/kv-inject"]

# Default command (shows help)
CMD ["--help"]
