# Enable modern BuildKit features and syntax parser
# syntax=docker/dockerfile:1

# =========================================================
# Stage 1: Builder Stage
# =========================================================
# Use official Go Alpine image with pinned immutable digest for build reproducibility
FROM golang:1.23-alpine@sha256:383395b794dffa5b53012a212365d40c8e37109a626ca30d6151c8348d380b5f AS builder

# Set working directory for all build operations
WORKDIR /src

# Copy module files first to maximize Docker layer caching
COPY go.mod go.sum ./

# Download and verify Go dependencies (cached unless go.mod or go.sum changes)
RUN go mod download && go mod verify

# Copy the rest of the source code
COPY . .

# Build a fully static binary:
# - CGO_ENABLED=0: Removes C library dependencies for pure Go static execution
# - GOOS/GOARCH: Explicitly target Linux amd64
# - -trimpath: Removes absolute host file paths from the binary for security and reproducibility
# - -ldflags="-w -s -extldflags '-static'": Omit debug information/symbol tables and force static linking
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-w -s -extldflags '-static'" -o /main ./cmd/app

# =========================================================
# Stage 2: Final Minimal Runtime Stage
# =========================================================
# Use distroless static Debian image (contains no shell, package manager, or unnecessary binaries)
FROM gcr.io/distroless/static-debian12@sha256:d75cdd72874d4790092fcb1b058493ecf6bb5bf2b2b897045b00ff01d91843f2

# Copy system SSL/TLS root certificates to allow outbound HTTPS requests
COPY --from=builder --chown=nonroot:nonroot /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the application binary from the builder stage with non-root ownership
COPY --from=builder --chown=nonroot:nonroot /main /app/main

# Run as unprivileged nonroot user (UID 65532) for security hardening
USER nonroot:nonroot

# Define default executable to run on container start
ENTRYPOINT ["/app/main"]