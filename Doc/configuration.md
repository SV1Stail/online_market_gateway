# Gateway configuration

The gateway reads configuration from environment variables only. It never
requires `DATABASE_URL`, `REDIS_URL` or token-signing secrets.

## Variables

- `GATEWAY_HTTP_ADDRESS` — HTTP listen address, default `:8080`.
- `GATEWAY_GRPC_TARGET` — backend gRPC target, default `api:8080`.
- `GATEWAY_GRPC_INSECURE` — explicitly permits plaintext traffic to the gRPC
  target. Use only inside an isolated network.
- `GATEWAY_GRPC_CA_CERT_FILE` — optional custom CA certificate for a TLS gRPC
  target.
- `GATEWAY_GRPC_SERVER_NAME` — optional TLS server name override.
- `GATEWAY_ALLOWED_ORIGINS` — comma-separated exact HTTP/HTTPS origins. Leave
  empty when the site and API use the same origin.
- `GATEWAY_TRUSTED_PROXY_CIDRS` — optional comma-separated proxy networks in
  front of the gateway. Incoming `X-Forwarded-For` is trusted only when the
  direct HTTP peer belongs to one of these networks.
- `GATEWAY_REQUEST_TIMEOUT` — HTTP request timeout, default `6s`.
- `GATEWAY_SHUTDOWN_TIMEOUT` — graceful shutdown timeout, default `10s`.
- `GATEWAY_HEALTH_TIMEOUT` — gRPC readiness-check timeout, default `2s`.
- `GATEWAY_MAX_REQUEST_BODY_BYTES` — maximum HTTP body size, default 1 MiB.

## Behaviour

- Liveness: `GET /healthz`
- Readiness: `GET /readyz` (checks backend gRPC health)
- Forwarded headers allowlist: `Authorization` (grpc-gateway built-in; do not
  re-add it in the custom matcher), `X-Request-ID`
- Client IP is derived and sent as gRPC metadata `x-forwarded-for`
- JSON uses protojson lowerCamelCase; `int64`/`uint64` remain strings
- Errors keep the gRPC status JSON envelope; `Retry-After` is set from
  `google.rpc.RetryInfo`
- Request/response bodies are never logged

## Contracts

The `.proto` source stays in `online_market`. Generated Go stubs are published
as the versioned `github.com/SV1Stail/online_market/contracts` module. Gateway
pins a version in `go.mod` and builds from its vendor snapshot, without a sibling
checkout or network access.
