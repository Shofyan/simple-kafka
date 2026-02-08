# ===== Build Stage =====
FROM --platform=linux/amd64 golang:1.25.1-alpine AS builder
RUN apk add --no-cache build-base
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o consumer

# ===== Runtime Stage =====
# TAMBAHKAN --platform=linux/amd64 DI SINI JUGA
FROM --platform=linux/amd64 alpine:3.19

# Pasang gcompat untuk kompatibilitas musl dengan library C standar
RUN apk add --no-cache libc6-compat gcompat

WORKDIR /app
COPY --from=builder /app/consumer .

CMD ["./consumer"]