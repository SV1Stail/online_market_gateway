package httpgateway

import (
	"net/http"
	"net/netip"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIncomingHeaderMatcherAllowlist(t *testing.T) {
	key, allowed := incomingHeaderMatcher("X-Request-ID")
	require.True(t, allowed)
	require.Equal(t, "x-request-id", key)

	// Authorization is forwarded by grpc-gateway itself; matching it again
	// would duplicate metadata and break backend auth (expects exactly one value).
	_, allowed = incomingHeaderMatcher("Authorization")
	require.False(t, allowed)

	_, allowed = incomingHeaderMatcher("Grpc-Metadata-Admin-ID")
	require.False(t, allowed)

	_, allowed = incomingHeaderMatcher("X-Forwarded-For")
	require.False(t, allowed)
}

func TestResolveClientIPIgnoresUntrustedForwardedHeader(t *testing.T) {
	request := &http.Request{RemoteAddr: "203.0.113.10:443"}
	request.Header = http.Header{}
	request.Header.Set("X-Forwarded-For", "198.51.100.7")

	clientIP, ok := resolveClientIP(request, nil)
	require.True(t, ok)
	require.Equal(t, netip.MustParseAddr("203.0.113.10"), clientIP)
}

func TestResolveClientIPUsesTrustedProxyChain(t *testing.T) {
	request := &http.Request{RemoteAddr: "172.30.0.2:443"}
	request.Header = http.Header{}
	request.Header.Set("X-Forwarded-For", "198.51.100.7")

	clientIP, ok := resolveClientIP(request, []netip.Prefix{netip.MustParsePrefix("172.30.0.0/24")})
	require.True(t, ok)
	require.Equal(t, netip.MustParseAddr("198.51.100.7"), clientIP)
}
