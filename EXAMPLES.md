# Exemplos de Uso do Service Monitor

## Cenários Reais de Monitoramento

### 1. Monitoramento de API REST

```bash
# API de produção
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "API de Usuários",
    "type": "http",
    "endpoint": "https://api.minhaempresa.com/users/health",
    "interval": 30,
    "timeout": 10,
    "expected_status": 200
  }'

# API de pagamentos (mais crítica)
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "API de Pagamentos",
    "type": "http",
    "endpoint": "https://payments.minhaempresa.com/health",
    "interval": 15,
    "timeout": 5,
    "expected_status": 200
  }'
```

### 2. Monitoramento de Banco de Dados

```bash
# PostgreSQL de produção
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "PostgreSQL Produção",
    "type": "tcp",
    "endpoint": "db.minhaempresa.com:5432",
    "interval": 60,
    "timeout": 5
  }'

# Redis Cache
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Redis Cache",
    "type": "tcp",
    "endpoint": "redis.minhaempresa.com:6379",
    "interval": 30,
    "timeout": 3
  }'
```

### 3. Monitoramento de Microserviços

```bash
# Serviço de autenticação
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Auth Service",
    "type": "http",
    "endpoint": "https://auth.minhaempresa.com/health",
    "interval": 30,
    "timeout": 8
  }'

# Serviço de notificações
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Notification Service",
    "type": "http",
    "endpoint": "https://notifications.minhaempresa.com/health",
    "interval": 60,
    "timeout": 10
  }'

# Serviço gRPC
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "gRPC Analytics",
    "type": "grpc",
    "endpoint": "analytics.minhaempresa.com:9090",
    "interval": 45,
    "timeout": 7
  }'
```

### 4. Monitoramento de Infraestrutura

```bash
# Load Balancer
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Load Balancer",
    "type": "http",
    "endpoint": "https://lb.minhaempresa.com/health",
    "interval": 20,
    "timeout": 5
  }'

# CDN
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "CDN",
    "type": "http",
    "endpoint": "https://cdn.minhaempresa.com/health",
    "interval": 120,
    "timeout": 15
  }'
```

## Scripts de Automação

### Script para Criar Múltiplos Serviços

```bash
#!/bin/bash
# create-services.sh

API_BASE="http://localhost:8080/api/v1"

# Array de serviços para monitorar
services=(
  '{"name":"Google","type":"http","endpoint":"https://google.com","interval":60,"timeout":5}'
  '{"name":"GitHub","type":"http","endpoint":"https://github.com","interval":60,"timeout":5}'
  '{"name":"Local PostgreSQL","type":"tcp","endpoint":"localhost:5432","interval":30,"timeout":3}'
  '{"name":"Local Redis","type":"tcp","endpoint":"localhost:6379","interval":30,"timeout":3}'
)

echo "Criando serviços de monitoramento..."

for service in "${services[@]}"; do
  echo "Criando: $(echo $service | jq -r '.name')"
  curl -s -X POST "$API_BASE/services" \
    -H "Content-Type: application/json" \
    -d "$service" | jq .
  echo "---"
done

echo "Serviços criados com sucesso!"
```

### Script de Monitoramento

```bash
#!/bin/bash
# monitor-status.sh

API_BASE="http://localhost:8080/api/v1"

echo "=== STATUS DOS SERVIÇOS ==="
curl -s "$API_BASE/services" | jq -r '.[] | "\(.name): \(.status) (última verificação: \(.last_check // "nunca"))"'

echo -e "\n=== MÉTRICAS ==="
curl -s "$API_BASE/metrics" | jq -r '.[] | "\(.service_name): \(.uptime)% uptime, \(.avg_latency)ms latência média"'

echo -e "\n=== INCIDENTES RECENTES ==="
curl -s "$API_BASE/incidents?limit=5" | jq -r '.[] | "\(.title) [\(.severity)] - \(.status)"'
```

### Script de Health Check

```bash
#!/bin/bash
# health-check.sh

API_BASE="http://localhost:8080/api/v1"

# Verificar se a aplicação está saudável
health=$(curl -s "$API_BASE/health" | jq -r '.status')

if [ "$health" = "healthy" ]; then
  echo "✅ Service Monitor está funcionando"

  # Contar serviços por status
  services=$(curl -s "$API_BASE/services")
  total=$(echo "$services" | jq length)
  up=$(echo "$services" | jq '[.[] | select(.status == "up")] | length')
  down=$(echo "$services" | jq '[.[] | select(.status == "down")] | length')
  degraded=$(echo "$services" | jq '[.[] | select(.status == "degraded")] | length')

  echo "📊 Status: $up UP, $down DOWN, $degraded DEGRADED de $total serviços"

  if [ "$down" -gt 0 ]; then
    echo "⚠️  Serviços com problemas:"
    echo "$services" | jq -r '.[] | select(.status == "down") | "  - \(.name): \(.status)"'
    exit 1
  fi
else
  echo "❌ Service Monitor não está funcionando"
  exit 1
fi
```

## Integração com CI/CD

### GitHub Actions

```yaml
# .github/workflows/monitor-health.yml
name: Monitor Health Check

on:
  schedule:
    - cron: "*/5 * * * *" # A cada 5 minutos
  workflow_dispatch:

jobs:
  health-check:
    runs-on: ubuntu-latest
    steps:
      - name: Check Service Monitor Health
        run: |
          response=$(curl -s -o /dev/null -w "%{http_code}" ${{ secrets.MONITOR_URL }}/api/v1/health)
          if [ $response -eq 200 ]; then
            echo "✅ Service Monitor is healthy"
          else
            echo "❌ Service Monitor is unhealthy (HTTP $response)"
            exit 1
          fi

      - name: Check Critical Services
        run: |
          services=$(curl -s ${{ secrets.MONITOR_URL }}/api/v1/services)
          down_services=$(echo "$services" | jq '[.[] | select(.status == "down")] | length')

          if [ $down_services -gt 0 ]; then
            echo "⚠️ $down_services services are down"
            echo "$services" | jq -r '.[] | select(.status == "down") | "- \(.name)"'
            # Opcional: falhar o job se serviços críticos estiverem down
            # exit 1
          else
            echo "✅ All services are up"
          fi
```

### Jenkins Pipeline

```groovy
pipeline {
    agent any

    triggers {
        cron('H/5 * * * *')  // A cada 5 minutos
    }

    stages {
        stage('Health Check') {
            steps {
                script {
                    def response = sh(
                        script: "curl -s -o /dev/null -w '%{http_code}' ${env.MONITOR_URL}/api/v1/health",
                        returnStdout: true
                    ).trim()

                    if (response != '200') {
                        error("Service Monitor is unhealthy (HTTP ${response})")
                    }
                }
            }
        }

        stage('Check Services') {
            steps {
                script {
                    def services = sh(
                        script: "curl -s ${env.MONITOR_URL}/api/v1/services",
                        returnStdout: true
                    )

                    def downServices = sh(
                        script: "echo '${services}' | jq '[.[] | select(.status == \"down\")] | length'",
                        returnStdout: true
                    ).trim() as Integer

                    if (downServices > 0) {
                        echo "⚠️ ${downServices} services are down"
                        // Opcional: falhar o pipeline
                        // error("Critical services are down")
                    }
                }
            }
        }
    }

    post {
        failure {
            // Enviar notificação para Slack, email, etc.
            slackSend(
                channel: '#alerts',
                color: 'danger',
                message: "🚨 Service Monitor pipeline failed: ${env.BUILD_URL}"
            )
        }
    }
}
```

## Integração com Ferramentas de Monitoramento

### Prometheus Metrics (Exemplo de Endpoint)

```bash
# Criar endpoint customizado para Prometheus
curl -X GET http://localhost:8080/api/v1/metrics | jq -r '
.[] |
"# HELP service_uptime_percent Service uptime percentage
# TYPE service_uptime_percent gauge
service_uptime_percent{service=\"\(.service_name)\"} \(.uptime)

# HELP service_avg_latency_ms Service average latency in milliseconds
# TYPE service_avg_latency_ms gauge
service_avg_latency_ms{service=\"\(.service_name)\"} \(.avg_latency)

# HELP service_total_checks_total Total number of checks performed
# TYPE service_total_checks_total counter
service_total_checks_total{service=\"\(.service_name)\"} \(.total_checks)"
'
```

### Grafana Dashboard Query Examples

```sql
-- Uptime por serviço (últimas 24h)
SELECT
  service_name,
  uptime
FROM metrics
WHERE timestamp >= NOW() - INTERVAL '24 hours'

-- Latência média por hora
SELECT
  DATE_TRUNC('hour', timestamp) as hour,
  service_name,
  AVG(avg_latency) as avg_latency
FROM metrics
WHERE timestamp >= NOW() - INTERVAL '24 hours'
GROUP BY hour, service_name
ORDER BY hour

-- Incidentes por severidade
SELECT
  severity,
  COUNT(*) as count
FROM incidents
WHERE started_at >= NOW() - INTERVAL '7 days'
GROUP BY severity
```

## Casos de Uso Avançados

### 1. Monitoramento de SLA

```bash
# Script para calcular SLA
#!/bin/bash
sla_threshold=99.9

services=$(curl -s http://localhost:8080/api/v1/metrics)

echo "$services" | jq -r --arg threshold "$sla_threshold" '
.[] |
select(.uptime < ($threshold | tonumber)) |
"⚠️ SLA BREACH: \(.service_name) - \(.uptime)% (target: \($threshold)%)"
'
```

### 2. Alertas Customizados

```bash
# Script para alertas baseados em múltiplas condições
#!/bin/bash

metrics=$(curl -s http://localhost:8080/api/v1/metrics)

# Alertar se latência > 1000ms E uptime < 95%
echo "$metrics" | jq -r '
.[] |
select(.avg_latency > 1000 and .uptime < 95) |
"🚨 CRITICAL: \(.service_name) - High latency (\(.avg_latency)ms) and low uptime (\(.uptime)%)"
'

# Alertar se houve mais de 10 falhas na última hora
echo "$metrics" | jq -r '
.[] |
select(.failed_checks > 10) |
"⚠️ WARNING: \(.service_name) - High failure rate (\(.failed_checks) failures)"
'
```

### 3. Relatório Diário

```bash
#!/bin/bash
# daily-report.sh

API_BASE="http://localhost:8080/api/v1"
DATE=$(date +%Y-%m-%d)

echo "📊 RELATÓRIO DIÁRIO - $DATE"
echo "=================================="

# Resumo geral
services=$(curl -s "$API_BASE/services")
metrics=$(curl -s "$API_BASE/metrics")
incidents=$(curl -s "$API_BASE/incidents?limit=10")

total_services=$(echo "$services" | jq length)
avg_uptime=$(echo "$metrics" | jq '[.[].uptime] | add / length')
total_incidents=$(echo "$incidents" | jq length)

echo "📈 Resumo:"
echo "  - Total de serviços: $total_services"
echo "  - Uptime médio: $(printf "%.2f" $avg_uptime)%"
echo "  - Incidentes hoje: $total_incidents"

echo -e "\n🏆 Top 5 serviços (melhor uptime):"
echo "$metrics" | jq -r 'sort_by(-.uptime) | .[0:5] | .[] | "  \(.service_name): \(.uptime)%"'

echo -e "\n⚠️ Serviços com problemas:"
echo "$metrics" | jq -r 'select(.uptime < 99) | "  \(.service_name): \(.uptime)% uptime"'

echo -e "\n🚨 Incidentes recentes:"
echo "$incidents" | jq -r '.[] | "  [\(.severity)] \(.title) - \(.status)"'
```

Estes exemplos mostram como o Service Monitor pode ser integrado em diferentes cenários reais de produção, desde monitoramento básico até integração completa com pipelines de CI/CD e ferramentas de observabilidade.
