# syntax=docker/dockerfile:1.7

ARG GO_IMAGE=golang:1.27.2-alpine3.24
ARG RUNTIME_IMAGE=alpine:3.24

FROM ${GO_IMAGE} AS builder

ARG TARGETOS=linux
ARG TARGETARCH

# Layout matches the local replace path in go.mod:
#   online_market_gateway -> ../online_market/backend
WORKDIR /src/online_market_gateway

COPY --from=contracts / /src/online_market/backend/
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal

# -mod=vendor ignores replace, so a committed vendor snapshot of online_market
# would otherwise win over the contracts build-context. Refresh stubs from the
# supplied backend before compiling.
RUN rm -rf vendor/github.com/SV1Stail/online_market \
    && mkdir -p vendor/github.com/SV1Stail/online_market \
    && cp -a /src/online_market/backend/gen vendor/github.com/SV1Stail/online_market/gen \
    && test -f vendor/github.com/SV1Stail/online_market/gen/online_market/v1/order.pb.go

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -mod=vendor -trimpath -ldflags="-s -w" \
    -o /out/online-market-gateway ./cmd/gateway

FROM ${RUNTIME_IMAGE}

ARG VERSION
ARG REVISION
ARG BUILD_DATE

LABEL org.opencontainers.image.title="online-market-gateway" \
      org.opencontainers.image.description="HTTP/JSON gRPC gateway" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${REVISION}" \
      org.opencontainers.image.created="${BUILD_DATE}"

RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app

COPY --from=builder --chown=app:app /out/online-market-gateway /usr/local/bin/online-market-gateway

USER app
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=3 \
    CMD nc -z 127.0.0.1 8080 || exit 1

ENTRYPOINT ["online-market-gateway"]
