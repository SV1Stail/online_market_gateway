## Назначение проекта

Отдельный HTTP/JSON gRPC-Gateway. Преобразует HTTPS+JSON в внутренний gRPC.
Не содержит бизнес-логику и не обращается к PostgreSQL/Redis.

Реплики этого сервиса могут обслуживать несколько backend-сервисов.
Исходные `.proto`, HTTP mappings и OpenAPI принадлежат backend-репозиторию.
Сгенерированный Go-код публикуется отдельным модулем `online_market/contracts`;
gateway импортирует его зафиксированную версию.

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

Gateway импортирует сгенерированный пакет
`github.com/SV1Stail/online_market/contracts/gen/online_market/v1`.
Не храни `.proto` или собственный `gen/` в этом репозитории. Vendored-копия
опубликованного пакета допустима. Обновляй версию модуля и `vendor/` только
после публикации контракта; инструкции в `README.md`.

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
