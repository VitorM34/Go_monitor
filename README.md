# Monitor Inteligente de Serviços (Service Monitoring Platform)

## 🎯 Visão Geral

O Monitor Inteligente de Serviços é uma plataforma robusta desenvolvida em **Go** para monitoramento de serviços em tempo real. O sistema monitora APIs REST, serviços HTTP/HTTPS, TCP e gRPC, detectando indisponibilidade, lentidão e comportamentos anômalos com alertas inteligentes.

### ✨ Principais Funcionalidades

- **🔄 Monitoramento Concorrente**: Utiliza goroutines e channels para execução paralela de checks
- **🌐 Múltiplos Protocolos**: Suporte a HTTP/HTTPS, TCP e gRPC
- **🧠 Detecção Inteligente**: Identifica falhas, lentidão e comportamentos anômalos
- **📢 Sistema de Alertas**: Notificações via Slack, Email e Webhook
- **📊 Dashboard em Tempo Real**: Interface web para visualização de status
- **💾 Persistência**: Armazenamento de histórico e métricas em PostgreSQL
- **🐳 Containerização**: Deploy completo via Docker Compose
- **⚡ Alta Performance**: Engine otimizada com worker pools e circuit breakers

### 🏗️ Arquitetura

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Dashboard     │    │   API REST      │    │  Monitoring     │
│   (Frontend)    │◄──►│   (Handlers)    │◄──►│   Engine        │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │                       │
                                ▼                       ▼
                       ┌─────────────────┐    ┌─────────────────┐
                       │   PostgreSQL    │    │  Alert System   │
                       │   (Database)    │    │  (Notifications)│
                       └─────────────────┘    └─────────────────┘
```

## 🚀 Instalação Rápida

### Pré-requisitos

- Docker e Docker Compose
- Git

### 1. Clone e Configure

```bash
git clone <repository-url>
cd service-monitor
cp .env.example .env
```

### 2. Execute o Sistema

```bash
docker-compose up -d
```

### 3. Acesse

- **Dashboard**: http://localhost:8080
- **API**: http://localhost:8080/api/v1
- **Health Check**: http://localhost:8080/api/v1/health

## 📖 Documentação Completa

- **[📋 Guia de Instalação](INSTALL.md)** - Instruções detalhadas de instalação e configuração
- **[🔌 Documentação da API](API.md)** - Referência completa da API REST
- **[💡 Exemplos de Uso](EXAMPLES.md)** - Casos reais e scripts de automação

## 🛠️ Estrutura do Projeto

```
service-monitor/
├── cmd/server/              # Aplicação principal
├── internal/
│   ├── config/             # Configurações
│   ├── handlers/           # Handlers HTTP
│   ├── models/             # Modelos de dados
│   ├── repositories/       # Camada de dados
│   ├── services/           # Lógica de negócio
│   └── workers/            # Workers de monitoramento
├── pkg/
│   ├── database/           # Utilitários de banco
│   └── logger/             # Sistema de logs
├── migrations/             # Migrações do banco
├── web/                    # Assets do dashboard
├── docker-compose.yml      # Orquestração Docker
└── Dockerfile             # Imagem da aplicação
```

## 🔧 Comandos Úteis

```bash
# Ver todos os comandos disponíveis
make help

# Iniciar o sistema
make docker-run

# Ver logs em tempo real
make logs

# Criar serviço de exemplo
make create-example-service

# Ver status dos serviços
make get-services

# Ver métricas
make get-metrics
```

## 📊 Exemplos de Uso da API

### Criar Serviço HTTP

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

### Criar Serviço TCP

```bash
curl -X POST http://localhost:8080/api/v1/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "PostgreSQL",
    "type": "tcp",
    "endpoint": "localhost:5432",
    "interval": 60,
    "timeout": 3
  }'
```

### Ver Métricas

```bash
curl -s http://localhost:8080/api/v1/metrics | jq .
```

## 🔔 Configuração de Alertas

### Slack

1. Crie um webhook no Slack
2. Configure no `.env`:

```bash
SLACK_WEBHOOK_URL=https://hooks.slack.com/services/YOUR/SLACK/WEBHOOK
```

### Email (SMTP)

```bash
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASS=your-app-password
```

## 🏆 Valor Técnico e Profissional

### O que este projeto demonstra:

#### **Arquitetura de Software**

- Clean Architecture com separação clara de responsabilidades
- Padrões Repository e Service Layer
- Dependency Injection manual
- Estrutura de projeto profissional

#### **Programação Concorrente em Go**

- Worker pools com goroutines
- Channels para comunicação entre goroutines
- Context para controle de timeout e cancelamento
- Sync.WaitGroup para coordenação

#### **Observabilidade e Monitoramento**

- Logs estruturados com níveis
- Métricas de performance e disponibilidade
- Health checks e circuit breakers
- Alertas inteligentes com deduplicação

#### **DevOps e Infraestrutura**

- Containerização com Docker multi-stage
- Orquestração com Docker Compose
- Migrações de banco automatizadas
- Health checks e graceful shutdown

#### **APIs RESTful Profissionais**

- Versionamento de API
- Middleware de logging e CORS
- Tratamento de erros consistente
- Documentação completa

#### **Banco de Dados**

- Modelagem relacional otimizada
- Índices para performance
- Triggers e funções PostgreSQL
- Estratégias de retenção de dados

## 🎯 Casos de Uso Reais

- **DevOps/SRE**: Monitoramento de infraestrutura crítica
- **Microserviços**: Health checks de APIs distribuídas
- **E-commerce**: Monitoramento de APIs de pagamento
- **Fintech**: Compliance com SLA de disponibilidade
- **Startups**: Observabilidade com baixo custo

## 🔮 Roadmap de Evolução

- [ ] **Machine Learning**: Previsão de falhas baseada em padrões
- [ ] **Auto-healing**: Restart automático de serviços
- [ ] **Kubernetes**: Integração nativa com K8s
- [ ] **Multi-tenant**: Suporte a múltiplas organizações
- [ ] **SLA/SLO**: Relatórios avançados de disponibilidade
- [ ] **Grafana**: Dashboards profissionais
- [ ] **Mobile**: App para alertas críticos

## 🤝 Como Apresentar em Entrevistas

### **Para Backend Engineer**

- "Desenvolvi um sistema de monitoramento distribuído em Go que processa milhares de checks concorrentemente usando goroutines e channels"
- "Implementei circuit breakers e retry logic para aumentar a resiliência"
- "Arquitetura limpa com separação clara entre handlers, services e repositories"

### **Para DevOps/SRE**

- "Criei uma plataforma de observabilidade que monitora APIs, bancos e serviços TCP/gRPC"
- "Sistema containerizado com health checks, logs estruturados e alertas inteligentes"
- "Integração com Slack, email e webhooks para notificações em tempo real"

### **Para Arquiteto de Software**

- "Projetei uma arquitetura escalável que suporta múltiplos protocolos de monitoramento"
- "Implementei padrões como Repository, Service Layer e Dependency Injection"
- "Sistema preparado para escalar horizontalmente com worker pools configuráveis"

## 📈 Métricas de Qualidade

- **Cobertura de Testes**: Preparado para testes unitários e integração
- **Performance**: Capaz de monitorar centenas de serviços simultaneamente
- **Confiabilidade**: Graceful shutdown e recovery automático
- **Manutenibilidade**: Código limpo, documentado e bem estruturado
- **Escalabilidade**: Arquitetura preparada para crescimento

## 🏅 Diferenciais Técnicos

1. **Engine de Monitoramento Inteligente**: Não apenas pinga serviços, mas analisa padrões e previne falsos positivos
2. **Concorrência Otimizada**: Worker pools configuráveis com controle de recursos
3. **Alertas Contextuais**: Mensagens ricas com informações relevantes
4. **Dashboard Responsivo**: Interface moderna com WebSocket para updates em tempo real
5. **Pronto para Produção**: Health checks, logs estruturados, graceful shutdown

## 📄 Licença

MIT License - Veja [LICENSE](LICENSE) para detalhes.

---

**💡 Este projeto demonstra competências técnicas de nível sênior em Go, arquitetura de software, DevOps e sistemas distribuídos. Ideal para portfólio profissional e entrevistas técnicas.**
