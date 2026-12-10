# --- Build Stage ---
FROM golang:1.25-alpine AS builder
WORKDIR /app

# Copia dependências
COPY go.mod go.sum ./
RUN go mod download

# Copia código fonte
COPY . .

# 1. Compila a API
RUN CGO_ENABLED=0 GOOS=linux go build -o migration-tracker ./cmd/api

# 2. Compila o Admin CLI (ADICIONADO)
RUN CGO_ENABLED=0 GOOS=linux go build -o admin-cli ./cmd/admin

# --- Run Stage ---
FROM alpine:latest
WORKDIR /app

# Instala cliente Postgres (Necessário para o seu backup.go funcionar)
RUN apk --no-cache add ca-certificates tzdata postgresql-client

# Copia OS DOIS binários do builder
COPY --from=builder /app/migration-tracker .
COPY --from=builder /app/admin-cli .

# Copia arquivos estáticos
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static
COPY --from=builder /app/.env .

EXPOSE 8080

# O comando padrão continua sendo subir a API
CMD ["./migration-tracker"]