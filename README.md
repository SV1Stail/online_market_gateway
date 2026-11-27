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

Своя копия контрактов лежит в `api/proto`. Сгенерированный Go лежит в `gen/`
и импортируется как `github.com/SV1Stail/online_market_gateway/gen/online_market/v1`.

Обновление после правки `.proto`:

```shell
make proto-generate
```

Цель собирает контейнер с `protoc` и плагинами и записывает файлы в `gen/`.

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

Сборка использует `gen/` и `vendor/` из этого репозитория и не требует соседнего
checkout `online_market`.

Для отдельного локального Compose после запуска backend:

```shell
make local-up
```

Образ собирается из `gen/` этого репозитория. Gateway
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
