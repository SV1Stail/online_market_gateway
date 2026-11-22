GO ?= go
GATEWAY_IMAGE ?= online-market-gateway:local
CONTRACTS_CONTEXT ?= ../online_market/backend
PRODUCTION_VERSION ?=

.PHONY: format test build run docker-build docker-tools-check production-build

format:
	$(GO) fmt ./...

test:
	$(GO) test ./...

build:
	$(GO) build -o bin/gateway ./cmd/gateway

run:
	$(GO) run ./cmd/gateway

docker-tools-check:
	@command -v docker >/dev/null 2>&1 || { echo "docker is not installed or not available in PATH"; exit 1; }

docker-build: docker-tools-check
	docker build \
		--file build/Dockerfile \
		--build-context contracts=$(CONTRACTS_CONTEXT) \
		--tag $(GATEWAY_IMAGE) \
		.

production-build: docker-tools-check
	@test -n "$(PRODUCTION_VERSION)" || { echo "PRODUCTION_VERSION is required"; exit 1; }
	./build/production/build.sh "$(PRODUCTION_VERSION)"
