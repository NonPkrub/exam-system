# ── Build stage ──────────────────────────────────────────────────────────────
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

# Cache dependency downloads separately from source
COPY go.mod go.sum* ./
RUN go mod download || true

COPY . .

# go mod tidy handles any missing go.sum entries
RUN go mod tidy && go mod download

RUN CGO_ENABLED=0 GOOS=linux \
    go build -ldflags="-w -s" -o server ./cmd/api/main.go

# ── Run stage ─────────────────────────────────────────────────────────────────
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/server .

EXPOSE 8080
CMD ["./server"]
