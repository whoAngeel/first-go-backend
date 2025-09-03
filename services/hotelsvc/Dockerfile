# services/hotelsvc/Dockerfile
# --- Build stage ---
FROM golang:1.24 AS builder

WORKDIR /app
COPY . .

# Descargar dependencias y compilar
RUN go mod tidy
RUN go build -o hotelsvc ./cmd

# --- Run stage ---
FROM debian:bookworm-slim

WORKDIR /app

# Copiar binario desde el builder
COPY --from=builder /app/hotelsvc .

# Variables de entorno (configurable desde docker-compose)
ENV GIN_MODE=release

EXPOSE 8080

# Healthcheck opcional
HEALTHCHECK CMD ["curl", "-f", "http://localhost:8080/health"] || exit 1

CMD ["./hotelsvc"]
