## Назначение проекта

Отдельный HTTP/JSON gRPC-Gateway. Преобразует HTTPS+JSON в внутренний gRPC.
Не содержит бизнес-логику и не обращается к PostgreSQL/Redis.

Реплики этого сервиса могут обслуживать несколько backend-сервисов. Контракты
(`.proto`, сгенерированные `*.pb.go` / `*.pb.gw.go`, OpenAPI) принадлежат
соответствующим backend-репозиториям и сюда не копируются.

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
- `build/` — Docker и примеры окружения

## Контракты

Gateway импортирует сгенерированные пакеты backend-модулей, например
`github.com/SV1Stail/online_market/gen/online_market/v1`.

Локально используется `replace` на соседний репозиторий `online_market`.
Не храни `.proto` и не регенерируй контракты в этом репозитории.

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
