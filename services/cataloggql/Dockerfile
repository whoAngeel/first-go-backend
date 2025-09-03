# services/cataloggql/Dockerfile
# --- Build stage ---
FROM golang:1.22 AS builder

WORKDIR /app
COPY . .

# Descargar dependencias y compilar
RUN go mod tidy
RUN go build -o cataloggql ./cmd

# --- Run stage ---
FROM debian:bookworm-slim

WORKDIR /app

# Copiar binario desde el builder
COPY --from=builder /app/cataloggql .

# Variables de entorno (configurable desde docker-compose)
ENV GIN_MODE=release

EXPOSE 8090

# Healthcheck opcional
HEALTHCHECK CMD ["curl", "-f", "http://localhost:8090/health"] || exit 1

CMD ["./cataloggql"]
