package config

import (
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddress        string
	GRPCTarget         string
	GRPCInsecure       bool
	GRPCCACertificate  string
	GRPCServerName     string
	AllowedOrigins     []string
	TrustedProxyCIDRs  []netip.Prefix
	RequestTimeout     time.Duration
	ShutdownTimeout    time.Duration
	HealthTimeout      time.Duration
	MaxRequestBodySize int64
}

func Load() (*Config, error) {
	insecureTransport, err := boolValue("GATEWAY_GRPC_INSECURE", false)
	if err != nil {
		return nil, err
	}
	requestTimeout, err := duration("GATEWAY_REQUEST_TIMEOUT", 6*time.Second)
	if err != nil {
		return nil, err
	}
	shutdownTimeout, err := duration("GATEWAY_SHUTDOWN_TIMEOUT", 10*time.Second)
	if err != nil {
		return nil, err
	}
	healthTimeout, err := duration("GATEWAY_HEALTH_TIMEOUT", 2*time.Second)
	if err != nil {
		return nil, err
	}
	maxRequestBodySize, err := intValue("GATEWAY_MAX_REQUEST_BODY_BYTES", 1024*1024)
	if err != nil {
		return nil, err
	}

	caCertificate := strings.TrimSpace(os.Getenv("GATEWAY_GRPC_CA_CERT_FILE"))
	serverName := strings.TrimSpace(os.Getenv("GATEWAY_GRPC_SERVER_NAME"))
	if insecureTransport && (caCertificate != "" || serverName != "") {
		return nil, fmt.Errorf("GATEWAY_GRPC_CA_CERT_FILE and GATEWAY_GRPC_SERVER_NAME require TLS")
	}

	origins, err := origins(os.Getenv("GATEWAY_ALLOWED_ORIGINS"))
	if err != nil {
		return nil, err
	}
	trustedProxies, err := cidrs(os.Getenv("GATEWAY_TRUSTED_PROXY_CIDRS"))
	if err != nil {
		return nil, err
	}

	return &Config{
		HTTPAddress:        value("GATEWAY_HTTP_ADDRESS", ":8080"),
		GRPCTarget:         value("GATEWAY_GRPC_TARGET", "api:8080"),
		GRPCInsecure:       insecureTransport,
		GRPCCACertificate:  caCertificate,
		GRPCServerName:     serverName,
		AllowedOrigins:     origins,
		TrustedProxyCIDRs:  trustedProxies,
		RequestTimeout:     requestTimeout,
		ShutdownTimeout:    shutdownTimeout,
		HealthTimeout:      healthTimeout,
		MaxRequestBodySize: int64(maxRequestBodySize),
	}, nil
}

func value(name, fallback string) string {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	return raw
}

func boolValue(name string, fallback bool) (bool, error) {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean", name)
	}
	return parsed, nil
}

func duration(name string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration", name)
	}
	return parsed, nil
}

func intValue(name string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}
	return parsed, nil
}

func origins(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}

	result := make([]string, 0)
	seen := make(map[string]struct{})
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		parsed, err := url.Parse(item)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			return nil, fmt.Errorf("GATEWAY_ALLOWED_ORIGINS contains invalid origin %q", item)
		}
		origin := strings.ToLower(parsed.Scheme + "://" + parsed.Host)
		if _, exists := seen[origin]; exists {
			continue
		}
		seen[origin] = struct{}{}
		result = append(result, origin)
	}
	return result, nil
}

func cidrs(raw string) ([]netip.Prefix, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	result := make([]netip.Prefix, 0)
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(item)
		if err != nil {
			return nil, fmt.Errorf("GATEWAY_TRUSTED_PROXY_CIDRS contains invalid CIDR %q", item)
		}
		result = append(result, prefix.Masked())
	}
	return result, nil
}
