GO ?= go
GATEWAY_IMAGE ?= online-market-gateway:local
PRODUCTION_VERSION ?= 1.0.0
LOCAL_ENV ?= build/.env
LOCAL_COMPOSE := docker compose --env-file $(LOCAL_ENV) -f build/docker-compose.yml
PROTO_ROOT := api/proto
PROTO_GO_OUT := gen
PROTO_OPENAPI_OUT := gen/openapi
PROTO_PACKAGE := online_market/v1
PROTO_FILES := $(shell cd $(PROTO_ROOT) && find $(PROTO_PACKAGE) -type f -name '*.proto' -print | sort)
PROTO_HTTP_CONFIG := http/online_market_v1.yaml
PROTO_OPENAPI_CONFIG := http/online_market_v1.openapi.yaml
PROTO_DOCKER_CONTEXT := build/proto
PROTO_DOCKER_IMAGE ?= online-market-gateway-proto-generator:local
PROTO_GO_IMAGE ?= golang:1.27.2-alpine3.24
PROTOC_GEN_GO_VERSION ?= v1.36.12
PROTOC_GEN_GO_GRPC_VERSION ?= v1.6.2
PROTOC_GEN_GRPC_GATEWAY_VERSION ?= v2.32.0

.PHONY: format test build run docker-build docker-tools-check production-build local-up local-down local-logs local-ps proto-generate proto-docker-build

# Generates protobuf, gRPC, HTTP gateway and OpenAPI files from api/proto.
proto-generate: proto-docker-build
	@mkdir -p $(PROTO_GO_OUT)
	@mkdir -p $(PROTO_OPENAPI_OUT)
	docker run --rm \
		--user "$(shell id -u):$(shell id -g)" \
		--volume "$(CURDIR)/$(PROTO_ROOT):/workspace/proto:ro" \
		--volume "$(CURDIR)/$(PROTO_GO_OUT):/workspace/out" \
		--volume "$(CURDIR)/$(PROTO_OPENAPI_OUT):/workspace/openapi" \
		$(PROTO_DOCKER_IMAGE) \
		--proto_path=. \
		--proto_path=/usr/include \
		--go_out=/workspace/out \
		--go_opt=paths=source_relative \
		--go-grpc_out=/workspace/out \
		--go-grpc_opt=paths=source_relative,require_unimplemented_servers=true \
		--grpc-gateway_out=/workspace/out \
		--grpc-gateway_opt=paths=source_relative \
		--grpc-gateway_opt=grpc_api_configuration=$(PROTO_HTTP_CONFIG) \
		--openapiv2_out=/workspace/openapi \
		--openapiv2_opt=grpc_api_configuration=$(PROTO_HTTP_CONFIG) \
		--openapiv2_opt=openapi_configuration=$(PROTO_OPENAPI_CONFIG) \
		--openapiv2_opt=allow_merge=true \
		--openapiv2_opt=merge_file_name=online_market \
		--openapiv2_opt=output_format=json \
		$(PROTO_FILES)

proto-docker-build: docker-tools-check
	docker build \
		--build-arg GO_IMAGE=$(PROTO_GO_IMAGE) \
		--build-arg PROTOC_GEN_GO_VERSION=$(PROTOC_GEN_GO_VERSION) \
		--build-arg PROTOC_GEN_GO_GRPC_VERSION=$(PROTOC_GEN_GO_GRPC_VERSION) \
		--build-arg PROTOC_GEN_GRPC_GATEWAY_VERSION=$(PROTOC_GEN_GRPC_GATEWAY_VERSION) \
		--tag $(PROTO_DOCKER_IMAGE) \
		$(PROTO_DOCKER_CONTEXT)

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
