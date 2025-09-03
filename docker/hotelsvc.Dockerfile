# Multi-stage build para hotelsvc
FROM golang:1.24-alpine AS builder

# Install git para dependencias
RUN apk add --no-cache git

WORKDIR /app

# Copiar go.mod y go.sum primero (mejor caching)
COPY go.mod go.sum ./
RUN go mod download

# Copiar código fuente
COPY . .

# Build del binario
# RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o hotelsvc ./cmd/hotelsvc
RUN CGO_ENABLED=0 go build -o hotelsvc ./cmd/hotelsvc

# Imagen final - alpine mínima
FROM alpine:latest

# Instalar certificados SSL para HTTPS calls
RUN apk --no-cache add ca-certificates
WORKDIR /root/

# Copiar binario desde builder stage
COPY --from=builder /app/hotelsvc .

# Exponer puerto
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Comando de ejecución
CMD ["./hotelsvc"]