# syntax=docker/dockerfile:1

# --- Etapa de build ---------------------------------------------------------
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copia primeiro só os arquivos de dependência para aproveitar o cache do
# Docker: se go.mod/go.sum não mudarem, o `go mod download` não roda de novo
# a cada alteração de código.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 gera um binário estático, necessário para rodar na imagem
# final "scratch" (sem libc). -trimpath e -ldflags "-s -w" reduzem o tamanho
# do binário removendo símbolos de debug.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /room-service .

# --- Imagem final ------------------------------------------------------------
FROM scratch

# Certificados TLS + timezone, caso o serviço precise validar TLS (ex.: se o
# Redis/observabilidade migrarem para conexões TLS no futuro) ou formatar
# horários em fusos específicos.
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /room-service /room-service

EXPOSE 8081

ENTRYPOINT ["/room-service"]
