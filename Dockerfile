# ── Build stage ──────────────────────────────────────────────────────────────
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Bağımlılıkları önce kopyala (layer cache için)
COPY go.mod go.sum ./
RUN go mod download

# Kaynak kodu kopyala
COPY . .

# Binary derle
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

# ── Runtime stage ─────────────────────────────────────────────────────────────
FROM alpine:3.20

# Timezone ve sertifika
RUN apk add --no-cache tzdata ca-certificates

WORKDIR /app

COPY --from=builder /bin/api .

EXPOSE 8080

CMD ["./api"]
