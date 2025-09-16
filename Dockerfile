# Multi-stage build para otimizar tamanho da imagem
FROM golang:1.21-alpine AS builder

# Instalar dependências para CGO (necessário para SQLite)
RUN apk add --no-cache gcc musl-dev sqlite-dev

# Definir diretório de trabalho
WORKDIR /app

# Copiar arquivos de dependências
COPY go.mod go.sum ./

# Baixar dependências
RUN go mod download

# Copiar código fonte
COPY . .

# Compilar aplicação
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o api_crud_go_base .

# Estágio final - imagem mínima
FROM alpine:latest

# Instalar certificados SSL e SQLite
RUN apk --no-cache add ca-certificates sqlite

# Criar usuário não-root
RUN adduser -D -s /bin/sh appuser

# Definir diretório de trabalho
WORKDIR /app

# Copiar binário compilado
COPY --from=builder /app/api_crud_go_base .

# Criar diretório para banco de dados
RUN mkdir -p /app/data && chown appuser:appuser /app/data

# Copiar arquivos de configuração (se existirem)
# COPY --from=builder /app/config ./config

# Mudar para usuário não-root
USER appuser

# Expor porta
EXPOSE 8080

# Healthcheck
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Comando de execução
CMD ["./api_crud_go_base"]
