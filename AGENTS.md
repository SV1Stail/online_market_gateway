## Назначение проекта

Отдельный HTTP/JSON gRPC-Gateway. Преобразует HTTPS+JSON в внутренний gRPC.
Не содержит бизнес-логику и не обращается к PostgreSQL/Redis.

Реплики этого сервиса могут обслуживать несколько backend-сервисов.
Своя копия контрактов лежит в `api/proto`, сгенерированный Go — в `gen/`.
`make proto-generate` обновляет `gen/` через контейнер.

## Технологический стек

- Язык: Go
- HTTP→gRPC: grpc-gateway
- Менеджер зависимостей: go modules (`-mod=vendor` при сборке образов)
- Тестирование: unit-тесты (testify)
- Сборка и CI: docker, docker-compose

Не заменяй выбранные технологии без явного запроса.

## Структура репозитория

- `cmd/gateway/` — процесс gateway
- `internal/config/` — конфигурация только для gateway
- `internal/httpgateway/` — общий HTTP middleware, metadata, ошибки
- `internal/backends/` — регистрация handlers конкретных backend-сервисов
- `api/proto/` — своя копия `.proto`, HTTP mappings и OpenAPI-описания
- `gen/` — сгенерированные сообщения, gRPC и HTTP handlers
- `build/` — Docker и примеры окружения

## Контракты

Импортируй `github.com/SV1Stail/online_market_gateway/gen/online_market/v1`.
Не подключай модуль `online_market/contracts` и не подменяй его локальным каталогом.
После правки `api/proto` запускай `make proto-generate` и коммить изменённые файлы в `gen/`.

## Рабочий процесс

- Вноси минимально достаточные изменения.
- Новые backend-сервисы подключай отдельным пакетом в `internal/backends/`.
- Не скачивай зависимости самостоятельно без согласования; максимум подготовь
  `go.mod` с модулем и версией языка.
- Не прогоняй тесты и сборку без явного запроса.

## Безопасность

- Пересылай в gRPC только allowlist заголовков: `Authorization` (встроенно
  grpc-gateway, не дублировать в custom matcher), `X-Request-ID` и
  вычисленный `x-forwarded-for`.
- Не доверяй произвольному клиентскому `X-Forwarded-For` без
  `GATEWAY_TRUSTED_PROXY_CIDRS`.
- Не логируй тела запросов/ответов и секреты.
