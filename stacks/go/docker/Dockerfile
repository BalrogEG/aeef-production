# AEEF Production Tier – Go scratch-based multi-stage build
# Produces a minimal, distroless binary image for production deployment.

FROM golang:1.22-alpine AS builder

WORKDIR /app

# Cache dependency downloads
COPY go.mod go.sum ./
RUN go mod download

# Build the statically-linked server binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/server ./cmd/server

# -------------------------------------------------------------------
# Production image – scratch (no shell, no OS, minimal attack surface)
# -------------------------------------------------------------------
FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /bin/server /bin/server

# Run as non-root (nobody)
USER 65534:65534

EXPOSE 8080 9090

ENTRYPOINT ["/bin/server"]
