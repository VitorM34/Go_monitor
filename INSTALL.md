# Instalação e Configuração do Service Monitor

## Pré-requisitos

- Docker e Docker Compose
- Git
- (Opcional) Go 1.21+ para desenvolvimento local

## Instalação Rápida com Docker

### 1. Clone o Repositório

```bash
git clone <repository-url>
cd service-monitor
```

### 2. Configure as Variáveis de Ambiente

```bash
cp .env.example .env
```

Edite o arquivo `.env` com suas configurações:

```bash
# Configuração do Slack (opcional)
SLACK_WEBHOOK_URL=https://hooks.slack.com/services/YOUR/SLACK/WEBHOOK

# Configuração de Email (opcional)
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASS=your-app-password
```

### 3. Execute o Sistema

```bash
# Inicie todos os serviços
docker-compose up -d

# Verifique se os serviços estão rodando
docker-compose ps

# Veja os logs
docker-compose logs -f service-monitor
```

### 4. Acesse o Dashboard

- Dashboard: http://localhost:8080
- API: http://localhost:8080/api/v1
- Health Check: http://localhost:8080/api/v1/health

## Configuração de Alertas

### Slack

1. Crie um webhook no Slack:
   - Vá para https://api.slack.com/messaging/webhooks
   - Crie um novo webhook para seu workspace
   - Copie a URL do webhook

2. Configure no `.env`:

```bash
SLACK_WEBHOOK_URL=your-slack-webhook-url-here
```

### Email (SMTP)

Configure as variáveis SMTP no `.env`:

```bash
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASS=your-app-password  # Use App Password para Gmail
```

## Primeiros Passos

### 1. Criar Serviços para Monitorar

#### Serviço HTTP

```bash
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Google",
    "type": "http",
    "endpoint": "https://google.com",
    "interval": 30,
    "timeout": 5,
    "expected_status": 200
  }'
```

#### Serviço TCP

```bash
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "PostgreSQL Local",
    "type": "tcp",
    "endpoint": "localhost:5432",
    "interval": 60,
    "timeout": 3
  }'
```

#### Serviço gRPC

```bash
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "gRPC Service",
    "type": "grpc",
    "endpoint": "grpc.example.com:9090",
    "interval": 30,
    "timeout": 5
  }'
```

### 2. Verificar Status dos Serviços

```bash
# Listar todos os serviços
curl -s http://localhost:8080/api/v1/services | jq .

# Ver métricas
curl -s http://localhost:8080/api/v1/metrics | jq .

# Ver incidentes
curl -s http://localhost:8080/api/v1/incidents | jq .
```

## Comandos Úteis

### Usando o Makefile

```bash
# Ver todos os comandos disponíveis
make help

# Iniciar o sistema
make docker-run

# Ver logs
make logs

# Parar o sistema
make docker-stop

# Criar serviço de exemplo
make create-example-service

# Ver status dos serviços
make get-services

# Ver métricas
make get-metrics
```

### Gerenciamento Manual

```bash
# Parar todos os serviços
docker-compose down

# Parar e remover volumes (CUIDADO: apaga dados)
docker-compose down -v

# Rebuild e restart
docker-compose up --build -d

# Ver logs de um serviço específico
docker-compose logs -f service-monitor

# Executar comando no container
docker-compose exec service-monitor sh
```

## Desenvolvimento Local

### 1. Instalar Go

```bash
# Verificar versão do Go
go version  # Deve ser 1.21+
```

### 2. Instalar Dependências

```bash
go mod download
```

### 3. Executar PostgreSQL

```bash
# Apenas o banco de dados
docker-compose up -d postgres
```

### 4. Executar a Aplicação

```bash
# Configurar variáveis de ambiente
export DATABASE_URL="postgres://monitor:password@localhost:5432/service_monitor?sslmode=disable"
export PORT=8080

# Executar
go run ./cmd/server
```

## Configurações Avançadas

### Variáveis de Ambiente Completas

```bash
# Database
DATABASE_URL=postgres://monitor:password@localhost:5432/service_monitor?sslmode=disable

# Server
PORT=8080
LOG_LEVEL=info  # debug, info, warn, error
LOG_FORMAT=json  # json, text

# Worker
WORKER_POOL_SIZE=10

# Monitoring
DEFAULT_INTERVAL=60
DEFAULT_TIMEOUT=10
MAX_RETRIES=3

# Alerts
SLACK_WEBHOOK_URL=
SMTP_HOST=
SMTP_PORT=587
SMTP_USER=
SMTP_PASS=
```

### Personalizar Docker Compose

Você pode criar um `docker-compose.override.yml` para personalizar a configuração:

```yaml
version: "3.8"
services:
  service-monitor:
    environment:
      - LOG_LEVEL=debug
      - WORKER_POOL_SIZE=20
    ports:
      - "8081:8080" # Usar porta diferente
```

## Troubleshooting

### Problemas Comuns

#### 1. Erro de Conexão com Banco

```bash
# Verificar se o PostgreSQL está rodando
docker-compose ps postgres

# Ver logs do banco
docker-compose logs postgres

# Testar conexão
docker-compose exec postgres psql -U monitor -d service_monitor -c "SELECT 1;"
```

#### 2. Aplicação Não Inicia

```bash
# Ver logs detalhados
docker-compose logs service-monitor

# Verificar health check
curl http://localhost:8080/api/v1/health
```

#### 3. Alertas Não Funcionam

```bash
# Verificar configuração do Slack
echo $SLACK_WEBHOOK_URL

# Testar webhook manualmente
curl -X POST $SLACK_WEBHOOK_URL \
  -H "Content-Type: application/json" \
  -d '{"text":"Test message"}'
```

### Logs e Debugging

```bash
# Ver logs em tempo real
docker-compose logs -f

# Ver logs com timestamp
docker-compose logs -t service-monitor

# Filtrar logs por nível
docker-compose logs service-monitor | grep ERROR
```

### Backup e Restore

```bash
# Backup do banco
make backup-db

# Restore do banco
make restore-db
```

## Monitoramento de Produção

### Health Checks

- Aplicação: `GET /api/v1/health`
- Métricas: `GET /api/v1/metrics`

### Logs Estruturados

A aplicação gera logs em formato JSON quando `LOG_FORMAT=json`:

```json
{
  "level": "info",
  "msg": "Service check completed",
  "service_id": 1,
  "status": "success",
  "latency": 150,
  "time": "2024-01-20T10:05:00Z"
}
```

### Métricas

O sistema expõe métricas através da API que podem ser integradas com Prometheus, Grafana, etc.

## Próximos Passos

1. Configure alertas para seus canais de comunicação
2. Adicione seus serviços críticos para monitoramento
3. Configure dashboards personalizados
4. Integre com ferramentas de observabilidade existentes
5. Configure backup automático do banco de dados

Para mais informações, consulte:

- [API Documentation](API.md)
- [README.md](README.md)
