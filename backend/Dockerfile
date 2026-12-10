# Stage 1: Build Go binary
FROM golang:1.25-alpine AS builder

WORKDIR /src

# Install git and ca-certificates for module downloads and TLS
RUN apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build statically linked minimal binary (~20MB total runtime image)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -o /out/findit-api \
    ./cmd/api

# Stage 2: Minimal Alpine runtime
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata wget \
    && addgroup -S findit && adduser -S findit -G findit

WORKDIR /app

COPY --from=builder /out/findit-api /app/findit-api
COPY --from=builder /src/migrations /app/migrations

RUN mkdir -p /app/uploads && chown -R findit:findit /app

USER findit

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/api/v1/health || exit 1

ENTRYPOINT ["/app/findit-api"]
