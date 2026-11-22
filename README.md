# online_market_gateway

Отдельный HTTP/JSON gateway для gRPC backend-сервисов. Сейчас подключены
контракты `online_market`; процесс можно расширять другими backends без
копирования `.proto` в этот репозиторий.

## Роль

```text
Browser
   │ HTTPS + JSON
   ▼
online_market_gateway
   │ internal gRPC + metadata
   ▼
online_market API
```

Gateway только преобразует HTTP/JSON ↔ gRPC. Бизнес-логика, PostgreSQL и Redis
остаются в backend-сервисах.

## Контракты

Источник истины — репозиторий `online_market`:

- `backend/api/proto/` — protobuf и HTTP mappings;
- `backend/gen/online_market/v1/` — сгенерированные Go stubs и `*.pb.gw.go`.

Этот репозиторий импортирует пакет
`github.com/SV1Stail/online_market/gen/online_market/v1` и регистрирует handlers
в `internal/backends/onlinemarket`.

Локально в `go.mod` задан `replace` на `../online_market/backend`.

## Локальный запуск

1. Поднимите API из репозитория `online_market`.
2. Подготовьте зависимости gateway (`go mod tidy` / `go mod vendor` — по
   согласованию с командой).
3. Запустите:

```shell
export GATEWAY_GRPC_TARGET=127.0.0.1:8080
export GATEWAY_GRPC_INSECURE=true
make run
```

Либо соберите образ:

```shell
make docker-build CONTRACTS_CONTEXT=../online_market/backend
```

Сборка с `-mod=vendor` перед компиляцией подменяет vendored-контракты
`online_market` содержимым `CONTRACTS_CONTEXT`, чтобы образ не собирался со
устаревшим snapshot.

Compose в `online_market` поднимает gateway как отдельный сервис с образом
из этого репозитория.

## Конфигурация

См. `build/.env.example`. Основные переменные:

- `GATEWAY_HTTP_ADDRESS`
- `GATEWAY_GRPC_TARGET`
- `GATEWAY_GRPC_INSECURE` / TLS CA
- `GATEWAY_ALLOWED_ORIGINS`
- `GATEWAY_TRUSTED_PROXY_CIDRS`
- `GATEWAY_REQUEST_TIMEOUT`
- `GATEWAY_MAX_REQUEST_BODY_BYTES`

## Промышленная сборка

```shell
PRODUCTION_VERSION=1.0.0 make production-build
```

Скрипт пишет `GATEWAY_IMAGE` в `build/production/.images.env`. Этот образ
подключается в Compose `online_market`.
