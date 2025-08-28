# Sistema de Leilões com Fechamento Automático

Este projeto implementa um sistema de leilões em Go com funcionalidade de fechamento automático baseado em tempo configurável.

## Funcionalidade de Fechamento Automático

### Como Funciona

1. **Criação do Leilão**: Quando um leilão é criado, o sistema inicia automaticamente uma goroutine
2. **Temporizador**: A goroutine aguarda o tempo configurado na variável de ambiente `AUCTION_INTERVAL`
3. **Fechamento Automático**: Após o tempo expirar, o leilão é automaticamente marcado como `Completed` no banco de dados

### Variáveis de Ambiente

- `AUCTION_INTERVAL`: Duração do leilão (ex: "5m", "1h", "30s")
  - Padrão: "5m" (5 minutos)

## Como Executar

### Pré-requisitos

- Docker e Docker Compose
- Go 1.20 ou superior (para desenvolvimento local)

### Execução com Docker

1. Configure as variáveis de ambiente:
```bash
cp cmd/auction/env.example cmd/auction/.env
# Edite o arquivo .env conforme necessário
```

2. Execute com Docker Compose:
```bash
docker-compose up --build
```

### Execução Local

1. Configure as variáveis de ambiente:
```bash
export AUCTION_INTERVAL="5m"
export MONGODB_URI="mongodb://localhost:27017"
```

2. Execute a aplicação:
```bash
go run cmd/auction/main.go
```

## Testes

### Executar Testes

```bash
# Testes unitários
go test ./...

# Testes específicos de fechamento automático
go test ./internal/infra/database/auction/ -v
```

## Estrutura da Implementação

A funcionalidade foi implementada de forma simples no arquivo `internal/infra/database/auction/create_auction.go`:

- **`getAuctionInterval()`**: Função que lê a variável de ambiente `AUCTION_INTERVAL`
- **`autoCloseAuction()`**: Goroutine que aguarda o tempo e fecha o leilão automaticamente
- **Integração**: Chamada automática da goroutine no método `CreateAuction`

## Configurações Recomendadas

### Desenvolvimento
- `AUCTION_INTERVAL`: "1m" (1 minuto)

### Produção
- `AUCTION_INTERVAL`: "24h" (24 horas)

## Endpoints da API

- `GET /auction` - Lista todos os leilões
- `GET /auction/:auctionId` - Busca leilão por ID
- `POST /auction` - Cria novo leilão (com fechamento automático)
- `POST /bid` - Cria novo lance
- `GET /bid/:auctionId` - Lista lances de um leilão
