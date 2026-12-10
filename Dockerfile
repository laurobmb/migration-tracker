# --- Build Stage ---
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS builder
ARG TARGETOS=linux
ARG TARGETARCH=amd64
WORKDIR /app

# Copia dependências
COPY go.mod go.sum ./
RUN go mod download

# Copia código fonte
COPY . .

# 1. Compila a API
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -ldflags="-s -w" -o migration-tracker ./cmd/api

# 2. Compila o Admin CLI
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -ldflags="-s -w" -o admin-cli ./cmd/admin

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

EXPOSE 8080

# O comando padrão continua sendo subir a API
CMD ["./migration-tracker"]