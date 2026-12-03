# Build stage — builds api, worker, and migrate binaries in one image
FROM golang:1.24-alpine AS builder

WORKDIR /app
RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum* ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY migrations/ ./migrations/

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /out/worker ./cmd/worker \
 && CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /out/migrate ./cmd/migrate

# Runtime stage
FROM alpine:3.21

WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /out/api /app/api
COPY --from=builder /out/worker /app/worker
COPY --from=builder /out/migrate /app/migrate
COPY --from=builder /app/migrations /app/migrations

EXPOSE 8080
ENV PORT=8080
ENV APP_ENV=production

# Default entrypoint runs HTTP API. For Easypanel worker service, override command to: /app/worker
CMD ["/app/api"]
