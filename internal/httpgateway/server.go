package httpgateway

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/protobuf/encoding/protojson"
)

type Options struct {
	AllowedOrigins     []string
	TrustedProxyCIDRs  []netip.Prefix
	RequestTimeout     time.Duration
	HealthTimeout      time.Duration
	MaxRequestBodySize int64
}

// RegisterFunc registers generated grpc-gateway handlers for one backend.
type RegisterFunc func(context.Context, *runtime.ServeMux, *grpc.ClientConn) error

func New(ctx context.Context, connection *grpc.ClientConn, options Options, logger *slog.Logger, registers ...RegisterFunc) (http.Handler, error) {
	if len(registers) == 0 {
		return nil, fmt.Errorf("at least one backend register function is required")
	}

	marshaler := &runtime.JSONPb{
		MarshalOptions: protojson.MarshalOptions{
			UseProtoNames:   false,
			UseEnumNumbers:  false,
			EmitUnpopulated: false,
		},
		UnmarshalOptions: protojson.UnmarshalOptions{
			DiscardUnknown: false,
		},
	}
	gatewayMux := runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, marshaler),
		runtime.WithIncomingHeaderMatcher(incomingHeaderMatcher),
		runtime.WithOutgoingHeaderMatcher(outgoingHeaderMatcher),
		runtime.WithMetadata(metadataAnnotator(options.TrustedProxyCIDRs)),
		runtime.WithErrorHandler(errorHandler),
		runtime.WithRoutingErrorHandler(routingErrorHandler),
	)

	for _, register := range registers {
		if err := register(ctx, gatewayMux, connection); err != nil {
			return nil, fmt.Errorf("register HTTP gateway handler: %w", err)
		}
	}

	healthClient := grpc_health_v1.NewHealthClient(connection)
	rootMux := http.NewServeMux()
	rootMux.HandleFunc("/healthz", methodGetOnly(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	rootMux.HandleFunc("/readyz", methodGetOnly(func(w http.ResponseWriter, r *http.Request) {
		healthContext, cancel := context.WithTimeout(r.Context(), options.HealthTimeout)
		defer cancel()
		response, err := healthClient.Check(healthContext, &grpc_health_v1.HealthCheckRequest{})
		if err != nil || response.GetStatus() != grpc_health_v1.HealthCheckResponse_SERVING {
			http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	rootMux.Handle("/", gatewayMux)

	handler := http.Handler(rootMux)
	handler = maxRequestBodyMiddleware(handler, options.MaxRequestBodySize)
	handler = requestTimeoutMiddleware(handler, options.RequestTimeout)
	handler = corsMiddleware(handler, options.AllowedOrigins)
	handler = loggingMiddleware(handler, logger)
	handler = requestIDMiddleware(handler, logger)
	handler = recoveryMiddleware(handler, logger)
	handler = securityHeadersMiddleware(handler)
	return handler, nil
}

func methodGetOnly(handler http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			writer.Header().Set("Allow", http.MethodGet)
			http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		handler(writer, request)
	}
}
