# GoExpert Lab 2 — Distributed Tracing com OTEL + Zipkin

Sistema de dois microsserviços que consultam o clima a partir de um CEP, com rastreamento distribuído via OpenTelemetry e Zipkin.

## Arquitetura

```
Cliente → Serviço A (porta 8080) → Serviço B (porta 8081)
                                         ↓
                              AwesomeAPI + OpenMeteoAPI
                ↓
          OTEL Collector → Zipkin (porta 9411)
```

## Pré-requisitos

- Docker e Docker Compose instalados
- Sem chave de API necessária — ambas as APIs externas são gratuitas e abertas

## Como executar

```bash
docker compose up --build
```

Aguarde todos os serviços iniciarem (cerca de 30 segundos na primeira vez).

## Como fazer uma requisição

Envie um `POST` para o Serviço A com o CEP desejado:

```bash
curl -s -X POST http://localhost:8080 \
  -H "Content-Type: application/json" \
  -d '{"cep": "01310100"}' | jq
```

Resposta esperada (200 OK):

```json
{
  "city": "São Paulo",
  "temp_C": 22.5,
  "temp_F": 72.5,
  "temp_K": 295.5
}
```

### Respostas de erro

| Status | Mensagem           | Causa                                     |
|--------|--------------------|-------------------------------------------|
| 422    | invalid zipcode    | CEP com formato inválido (≠ 8 dígitos)    |
| 404    | can not find zipcode | CEP correto mas não encontrado no ViaCEP |

### Exemplos de erro

```bash
# CEP inválido (menos de 8 dígitos)
curl -s -X POST http://localhost:8080 \
  -H "Content-Type: application/json" \
  -d '{"cep": "123"}'
# → 422 invalid zipcode

# CEP inexistente
curl -s -X POST http://localhost:8080 \
  -H "Content-Type: application/json" \
  -d '{"cep": "00000000"}'
# → 404 can not find zipcode
```

## Como visualizar os traces no Zipkin

1. Acesse **http://localhost:9411** no browser
2. Clique em **"Run Query"** (ou "Find Traces")
3. Selecione o serviço **`service-a`** ou **`service-b`** no filtro
4. Clique em um trace para visualizar o fluxo completo:
   - `service-a` → `service-b` → `lookup-zipcode` (AwesomeAPI) → `lookup-temperature` (OpenMeteoAPI)

## Variáveis de ambiente

### Serviço A

| Variável             | Padrão                  | Descrição                    |
|----------------------|-------------------------|------------------------------|
| `PORT`               | `8080`                  | Porta HTTP                   |
| `SERVICE_B_URL`      | `http://service-b:8081` | URL do Serviço B             |
| `OTEL_COLLECTOR_ADDR`| `otel-collector:4317`   | Endereço gRPC do collector   |
| `OTEL_SERVICE_NAME`  | `service-a`             | Nome do serviço no Zipkin    |

### Serviço B

| Variável              | Padrão                            | Descrição                    |
|-----------------------|-----------------------------------|------------------------------|
| `PORT`                | `8081`                            | Porta HTTP                   |
| `AWESOMEAPI_BASE_URL` | `https://cep.awesomeapi.com.br`   | URL base da AwesomeAPI (CEP) |
| `OPENMETEO_BASE_URL`  | `https://api.open-meteo.com`      | URL base do Open-Meteo       |
| `OTEL_COLLECTOR_ADDR` | `otel-collector:4317`             | Endereço gRPC do collector   |
| `OTEL_SERVICE_NAME`   | `service-b`                       | Nome do serviço no Zipkin    |
