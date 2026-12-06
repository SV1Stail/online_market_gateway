package httpgateway

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/stretchr/testify/require"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"
)

func TestRequestIDMiddlewareReplacesInvalidValue(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := requestIDMiddleware(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		require.NotEmpty(t, requestIDFromContext(request.Context()))
		require.Equal(t, requestIDFromContext(request.Context()), request.Header.Get(requestIDHeader))
		writer.WriteHeader(http.StatusNoContent)
	}), logger)

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(requestIDHeader, "not valid")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	require.Equal(t, http.StatusNoContent, response.Code)
	require.NotEqual(t, "not valid", response.Header().Get(requestIDHeader))
	require.True(t, validRequestID(response.Header().Get(requestIDHeader)))
}

func TestCORSMiddlewareRejectsUnknownOrigin(t *testing.T) {
	handler := corsMiddleware(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	}), []string{"https://shop.example.com"})

	request := httptest.NewRequest(http.MethodPost, "/api/v1/orders", nil)
	request.Header.Set("Origin", "https://attacker.example")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	require.Equal(t, http.StatusForbidden, response.Code)
}

func TestCORSMiddlewareLeavesSameOriginPolicyToBrowserWhenAllowlistIsEmpty(t *testing.T) {
	handler := corsMiddleware(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	}), nil)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/orders", nil)
	request.Header.Set("Origin", "https://shop.example.com")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	require.Equal(t, http.StatusNoContent, response.Code)
	require.Empty(t, response.Header().Get("Access-Control-Allow-Origin"))
}

func TestCORSMiddlewareHandlesPreflight(t *testing.T) {
	handler := corsMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("preflight reached the API handler")
	}), []string{"https://shop.example.com"})

	request := httptest.NewRequest(http.MethodOptions, "/api/v1/orders", nil)
	request.Header.Set("Origin", "https://shop.example.com")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	require.Equal(t, http.StatusNoContent, response.Code)
	require.Equal(t, "https://shop.example.com", response.Header().Get("Access-Control-Allow-Origin"))
}

func TestMaxRequestBodyMiddlewareRejectsKnownOversizedBody(t *testing.T) {
	handler := maxRequestBodyMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("oversized body reached the API handler")
	}), 4)

	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("12345"))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	require.Equal(t, http.StatusRequestEntityTooLarge, response.Code)
}

func TestErrorHandlerMapsFailedPrecondition(t *testing.T) {
	ctx := context.WithValue(context.Background(), requestIDContextKey, "request-1")
	response := httptest.NewRecorder()

	errorHandler(ctx, nil, nil, response, nil, status.Error(codes.FailedPrecondition, "not allowed"))

	require.Equal(t, http.StatusPreconditionFailed, response.Code)
	var body struct {
		Code    int32  `json:"code"`
		Message string `json:"message"`
	}
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
	require.Equal(t, int32(codes.FailedPrecondition), body.Code)
	require.Equal(t, "not allowed", body.Message)
	require.Equal(t, "request-1", response.Header().Get(requestIDHeader))
}

func TestErrorHandlerWritesRetryAfter(t *testing.T) {
	grpcStatus, err := status.New(codes.ResourceExhausted, "rate limit exceeded").WithDetails(&errdetails.RetryInfo{
		RetryDelay: durationpb.New(1500 * time.Millisecond),
	})
	require.NoError(t, err)
	response := httptest.NewRecorder()

	errorHandler(context.Background(), &runtime.ServeMux{}, nil, response, nil, grpcStatus.Err())

	require.Equal(t, http.StatusTooManyRequests, response.Code)
	require.Equal(t, "2", response.Header().Get("Retry-After"))
}
