# syntax=docker/dockerfile:1

FROM golang:1.21-alpine AS builder

# Instalar dependencias
RUN apk add --no-cache git ca-certificates tzdata

# Establecer directorio de trabajo
WORKDIR /app

# Copiar archivos de dependencias
COPY go.mod go.sum ./
RUN go mod download

# Copiar código fuente
COPY . .

# Build de la aplicación
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o mercadosur-api ./cmd/api-server

# Etapa final
FROM alpine:latest

# Instalar dependencias de runtime
RUN apk --no-cache add ca-certificates

# Crear usuario no-root
RUN addgroup -g 1001 -S appuser && \
    adduser -u 1001 -S appuser -G appuser

# Establecer directorio de trabajo
WORKDIR /root/

# Copiar binario desde la etapa de build
COPY --from=builder /app/mercadosur-api .

# Cambiar propietario
RUN chown appuser:appuser mercadosur-api

# Cambiar al usuario no-root
USER appuser

# Exponer puerto
EXPOSE 8080

# Comando para ejecutar la aplicación
CMD ["./mercadosur-api"]