# Developer Metrics Pipeline

Implementação do case técnico **Developer Metrics Pipeline** em Go

## Arquitetura

```text
[SQS: raw-events] -> [Processor] -> [SQS: processed-events] -> [Aggregator] -> [DynamoDB]
                                                                           -> [API REST]
```

## Componentes

| Componente | Responsabilidade |
|---|---|
| LocalStack | SQS + DynamoDB local |
| Processor | Consome `raw-events`, valida, enriquece e publica em `processed-events` |
| Aggregator | Consome `processed-events`, garante idempotência, agrega métricas e expõe API REST |

## Como rodar

### Pré-requisitos

- Docker
- Docker Compose
- AWS CLI, apenas para executar o script de seed a partir da máquina local

### Subir tudo

```bash
docker compose up --build
```

Esse comando sobe:

- LocalStack
- Processor
- Aggregator
- Filas SQS
- DLQs
- Tabelas DynamoDB

### Popular a fila com dados de teste

Em outro terminal:

```bash
bash scripts/seed.sh
```

O seed envia:

- Eventos válidos
- Eventos duplicados
- Eventos inválidos para demonstrar DLQ

## API REST

A API fica disponível na porta `8080`.

### Health check

```bash
curl http://localhost:8080/health
```

### Eventos de um desenvolvedor

```bash
curl http://localhost:8080/metrics/dev-123
```

### Resumo agregado

```bash
curl http://localhost:8080/metrics/dev-123/summary
```

Resposta esperada:

```json
{
  "developer_id": "dev-123",
  "total_commits": 22,
  "total_pull_requests": 5,
  "avg_review_time_minutes": 55,
  "events_processed": 6,
  "last_activity": "2026-04-17T10:30:00Z"
}
```

Os valores podem variar conforme o momento em que a fila terminou de processar.

## Como verificar DLQ

Depois de rodar o seed, aguarde alguns segundos e execute:

```bash
export AWS_ACCESS_KEY_ID=test
export AWS_SECRET_ACCESS_KEY=test
export AWS_DEFAULT_REGION=us-east-1

aws --endpoint-url=http://localhost:4566 --region us-east-1 sqs get-queue-url --queue-name raw-events-dlq --query 'QueueUrl' --output text
```

Com a URL retornada:

```bash
aws --endpoint-url=http://localhost:4566 sqs receive-message --queue-url "http://sqs.us-east-1.localhost.localstack.cloud:4566/000000000000/raw-events-dlq" --max-number-of-messages 10
```

## Testes

```bash
make test
```

Ou por serviço:

```bash
cd services/processor && go test ./...
cd services/aggregator && go test ./...
```

## Variáveis de ambiente principais

### Processor

| Variável | Descrição |
|---|---|
| `AWS_ENDPOINT` | Endpoint do LocalStack |
| `RAW_QUEUE_URL` | URL da fila `raw-events` |
| `PROCESSED_QUEUE_URL` | URL da fila `processed-events` |
| `PROCESSOR_ID` | Identificação da instância do Processor |
| `WORKERS` | Quantidade de workers concorrentes |
| `RETRY_ATTEMPTS` | Tentativas para publicar evento processado |
| `RETRY_BASE_MS` | Base do backoff exponencial |

### Aggregator

| Variável | Descrição |
|---|---|
| `AWS_ENDPOINT` | Endpoint do LocalStack |
| `PROCESSED_QUEUE_URL` | URL da fila `processed-events` |
| `EVENTS_TABLE` | Tabela de eventos individuais |
| `SUMMARY_TABLE` | Tabela de resumo por desenvolvedor |
| `HTTP_ADDR` | Endereço da API REST |
| `WORKERS` | Quantidade de workers concorrentes |

## O que faria diferente com mais tempo

- Adicionaria OpenTelemetry para tracing distribuído entre Processor e Aggregator.
- Adicionaria testes de integração com LocalStack via Docker.
- Melhoraria o modelo de agregação para suportar consultas por repositório e período.
- Adicionaria métricas Prometheus para throughput, falhas, retries e DLQ.