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

Источник `.proto` и HTTP mappings — `online_market/backend/api/proto`.
Сгенерированный Go-код публикуется отдельным модулем
`github.com/SV1Stail/online_market/contracts`. Gateway импортирует версию
`v0.1.0` из `go.mod`. Сгенерированный пакет находится в `vendor/` как
зафиксированная зависимость; собственных `.proto` и `gen/` здесь нет.
Выпуск новой версии описан в `online_market/contracts/README.md`; после него
обновите версию зависимости gateway, `go.sum` и vendor-снимок командой
`go mod vendor`. Текущая сборка использует vendor и не требует сети.

## Локальный запуск

Поднимите API из репозитория `online_market`, затем запустите gateway:

```shell
export GATEWAY_GRPC_TARGET=127.0.0.1:8080
export GATEWAY_GRPC_INSECURE=true
make run
```

Либо соберите образ:

```shell
make docker-build
```

Сборка использует vendored `contracts/v0.1.0` и не требует соседнего checkout
`online_market` или сетевого доступа к нему.

Для отдельного локального Compose после запуска backend:

```shell
make local-up
```

Образ использует версионированный модуль контрактов. Gateway
подключается к сети backend `online-market-local` и доступен на
`http://127.0.0.1:8082`. Параметры находятся в игнорируемом `build/.env`;
шаблон — `build/.env.example`. Для остановки используйте `make local-down`.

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
