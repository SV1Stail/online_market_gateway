GO ?= go
GATEWAY_IMAGE ?= online-market-gateway:local
PRODUCTION_VERSION ?=
LOCAL_ENV ?= build/.env
LOCAL_COMPOSE := docker compose --env-file $(LOCAL_ENV) -f build/docker-compose.yml

.PHONY: format test build run docker-build docker-tools-check production-build local-up local-down local-logs local-ps

format:
	GOFLAGS=-mod=vendor $(GO) fmt ./...

test:
	$(GO) test -mod=vendor ./...

build:
	$(GO) build -mod=vendor -o bin/gateway ./cmd/gateway

run:
	$(GO) run -mod=vendor ./cmd/gateway

docker-tools-check:
	@command -v docker >/dev/null 2>&1 || { echo "docker is not installed or not available in PATH"; exit 1; }

docker-build: docker-tools-check
	docker build \
		--file build/Dockerfile \
		--tag $(GATEWAY_IMAGE) \
		.

local-up: docker-tools-check
	$(LOCAL_COMPOSE) up --build --detach

local-down: docker-tools-check
	$(LOCAL_COMPOSE) down -v

local-logs: docker-tools-check
	$(LOCAL_COMPOSE) logs --follow gateway

local-ps: docker-tools-check
	$(LOCAL_COMPOSE) ps

production-build: docker-tools-check
	@test -n "$(PRODUCTION_VERSION)" || { echo "PRODUCTION_VERSION is required"; exit 1; }
	./build/production/build.sh "$(PRODUCTION_VERSION)"
