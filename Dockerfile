# Estágio de Compilação (Builder)
FROM golang:1.25-alpine AS builder

RUN apk update && apk upgrade --no-cache && \
    apk add --no-cache git build-base ca-certificates

WORKDIR /app

# Copia dependências primeiro
COPY go.mod go.sum* ./

# Download dos módulos
RUN CGO_ENABLED=0 go mod download || true

# Copia todo o código fonte
COPY . .

# Garante dependências resolvidas e compila binário estático
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o glpi-painel ./cmd/server/main.go

# ---------------------------------------------------------

# Estágio Final (Runner leve e estável)
FROM alpine:3.20

RUN apk update && apk upgrade --no-cache && \
    apk --no-cache add ca-certificates tzdata

ENV TZ=America/Sao_Paulo

WORKDIR /app

# Copia o binário compilado
COPY --from=builder /app/glpi-painel .

# Cria diretórios de logs e de dados persistentes (cores dos grupos)
RUN mkdir logs data

EXPOSE 8080

ENTRYPOINT ["./glpi-painel"]
