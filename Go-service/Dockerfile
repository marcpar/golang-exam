FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o go-service .

# ── Final image ──────────────────────────────────────────────────────────────
FROM alpine:3.19

WORKDIR /app
COPY --from=builder /app/go-service .

EXPOSE 8080

CMD ["./go-service"]
