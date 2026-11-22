package config

import (
	"net/netip"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLoadDefaults(t *testing.T) {
	clearGatewayEnvironment(t)

	result, err := Load()
	require.NoError(t, err)
	require.Equal(t, ":8080", result.HTTPAddress)
	require.Equal(t, "api:8080", result.GRPCTarget)
	require.False(t, result.GRPCInsecure)
	require.Equal(t, 6*time.Second, result.RequestTimeout)
	require.Equal(t, int64(1024*1024), result.MaxRequestBodySize)
	require.Empty(t, result.TrustedProxyCIDRs)
}

func TestLoadRejectsTLSSettingsForInsecureTransport(t *testing.T) {
	clearGatewayEnvironment(t)
	t.Setenv("GATEWAY_GRPC_INSECURE", "true")
	t.Setenv("GATEWAY_GRPC_CA_CERT_FILE", "/tmp/ca.pem")

	_, err := Load()
	require.EqualError(t, err, "GATEWAY_GRPC_CA_CERT_FILE and GATEWAY_GRPC_SERVER_NAME require TLS")
}

func TestLoadNormalizesAndDeduplicatesOrigins(t *testing.T) {
	clearGatewayEnvironment(t)
	t.Setenv("GATEWAY_ALLOWED_ORIGINS", "HTTPS://SHOP.EXAMPLE.COM, https://shop.example.com")

	result, err := Load()
	require.NoError(t, err)
	require.Equal(t, []string{"https://shop.example.com"}, result.AllowedOrigins)
}

func TestLoadRejectsOriginWithPath(t *testing.T) {
	clearGatewayEnvironment(t)
	t.Setenv("GATEWAY_ALLOWED_ORIGINS", "https://shop.example.com/app")

	_, err := Load()
	require.EqualError(t, err, `GATEWAY_ALLOWED_ORIGINS contains invalid origin "https://shop.example.com/app"`)
}

func TestLoadParsesTrustedProxyCIDRs(t *testing.T) {
	clearGatewayEnvironment(t)
	t.Setenv("GATEWAY_TRUSTED_PROXY_CIDRS", "172.30.0.0/24, 2001:db8::/64")

	result, err := Load()
	require.NoError(t, err)
	require.Equal(t, []netip.Prefix{
		netip.MustParsePrefix("172.30.0.0/24"),
		netip.MustParsePrefix("2001:db8::/64"),
	}, result.TrustedProxyCIDRs)
}

func TestLoadRejectsNonPositiveTimeouts(t *testing.T) {
	clearGatewayEnvironment(t)
	t.Setenv("GATEWAY_REQUEST_TIMEOUT", "0s")

	_, err := Load()
	require.EqualError(t, err, "GATEWAY_REQUEST_TIMEOUT must be a positive duration")

	clearGatewayEnvironment(t)
	t.Setenv("GATEWAY_SHUTDOWN_TIMEOUT", "-1s")

	_, err = Load()
	require.EqualError(t, err, "GATEWAY_SHUTDOWN_TIMEOUT must be a positive duration")
}

func TestLoadRejectsNonPositiveMaxRequestBodySize(t *testing.T) {
	clearGatewayEnvironment(t)
	t.Setenv("GATEWAY_MAX_REQUEST_BODY_BYTES", "0")

	_, err := Load()
	require.EqualError(t, err, "GATEWAY_MAX_REQUEST_BODY_BYTES must be a positive integer")

	clearGatewayEnvironment(t)
	t.Setenv("GATEWAY_MAX_REQUEST_BODY_BYTES", "-1")

	_, err = Load()
	require.EqualError(t, err, "GATEWAY_MAX_REQUEST_BODY_BYTES must be a positive integer")
}

func clearGatewayEnvironment(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"GATEWAY_HTTP_ADDRESS",
		"GATEWAY_GRPC_TARGET",
		"GATEWAY_GRPC_INSECURE",
		"GATEWAY_GRPC_CA_CERT_FILE",
		"GATEWAY_GRPC_SERVER_NAME",
		"GATEWAY_ALLOWED_ORIGINS",
		"GATEWAY_TRUSTED_PROXY_CIDRS",
		"GATEWAY_REQUEST_TIMEOUT",
		"GATEWAY_SHUTDOWN_TIMEOUT",
		"GATEWAY_HEALTH_TIMEOUT",
		"GATEWAY_MAX_REQUEST_BODY_BYTES",
	} {
		t.Setenv(name, "")
	}
}
