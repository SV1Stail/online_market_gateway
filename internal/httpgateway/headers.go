package httpgateway

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"strings"

	"google.golang.org/grpc/metadata"
)

const (
	requestIDHeader      = "X-Request-ID"
	forwardedForMetadata = "x-forwarded-for"
)

// incomingHeaderMatcher is an allowlist for extra HTTP headers copied into
// gRPC metadata. Authorization must not be listed here: grpc-gateway already
// forwards it as metadata "authorization", and a second copy makes the
// backend see len(authorization) != 1.
func incomingHeaderMatcher(key string) (string, bool) {
	if strings.EqualFold(key, requestIDHeader) {
		return strings.ToLower(requestIDHeader), true
	}
	return "", false
}

func outgoingHeaderMatcher(string) (string, bool) {
	return "", false
}

func metadataAnnotator(trustedProxies []netip.Prefix) func(context.Context, *http.Request) metadata.MD {
	return func(_ context.Context, request *http.Request) metadata.MD {
		clientIP, ok := resolveClientIP(request, trustedProxies)
		if !ok {
			return nil
		}
		return metadata.Pairs(forwardedForMetadata, clientIP.String())
	}
}

func resolveClientIP(request *http.Request, trustedProxies []netip.Prefix) (netip.Addr, bool) {
	remoteIP, ok := remoteAddrIP(request.RemoteAddr)
	if !ok {
		return netip.Addr{}, false
	}
	if !isTrusted(remoteIP, trustedProxies) {
		return remoteIP, true
	}

	forwarded := forwardedAddresses(request.Header.Values("X-Forwarded-For"))
	current := remoteIP
	for index := len(forwarded) - 1; index >= 0 && isTrusted(current, trustedProxies); index-- {
		candidate, err := netip.ParseAddr(forwarded[index])
		if err != nil {
			return remoteIP, true
		}
		current = normalizeIP(candidate)
	}
	return current, true
}

func remoteAddrIP(remoteAddr string) (netip.Addr, bool) {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	value, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}, false
	}
	return normalizeIP(value), true
}

func isTrusted(address netip.Addr, trustedProxies []netip.Prefix) bool {
	for _, prefix := range trustedProxies {
		if prefix.Contains(address) {
			return true
		}
	}
	return false
}

func normalizeIP(address netip.Addr) netip.Addr {
	return address.Unmap().WithZone("")
}

func forwardedAddresses(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		for _, item := range strings.Split(value, ",") {
			if item = strings.TrimSpace(item); item != "" {
				result = append(result, item)
			}
		}
	}
	return result
}
