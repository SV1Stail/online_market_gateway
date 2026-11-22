package httpgateway

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
)

func errorHandler(ctx context.Context, _ *runtime.ServeMux, _ runtime.Marshaler, writer http.ResponseWriter, _ *http.Request, err error) {
	httpStatus := 0
	var statusError *runtime.HTTPStatusError
	if errors.As(err, &statusError) {
		httpStatus = statusError.HTTPStatus
		err = statusError.Err
	}

	grpcStatus := status.Convert(err)
	if httpStatus == 0 {
		httpStatus = runtime.HTTPStatusFromCode(grpcStatus.Code())
		if grpcStatus.Code() == codes.FailedPrecondition {
			httpStatus = http.StatusPreconditionFailed
		}
	}
	if grpcStatus.Code() == codes.Unauthenticated {
		writer.Header().Set("WWW-Authenticate", "Bearer")
	}
	for _, detail := range grpcStatus.Details() {
		retryInfo, ok := detail.(*errdetails.RetryInfo)
		if !ok || retryInfo.GetRetryDelay() == nil {
			continue
		}
		seconds := int64((retryInfo.GetRetryDelay().AsDuration() + time.Second - 1) / time.Second)
		if seconds < 1 {
			seconds = 1
		}
		writer.Header().Set("Retry-After", strconv.FormatInt(seconds, 10))
	}

	if requestID := requestIDFromContext(ctx); requestID != "" {
		writer.Header().Set(requestIDHeader, requestID)
	}
	payload, marshalErr := protojson.Marshal(grpcStatus.Proto())
	if marshalErr != nil {
		grpcStatus = status.New(codes.Internal, "internal server error")
		payload = []byte(`{"code":13,"message":"internal server error"}`)
		httpStatus = http.StatusInternalServerError
	}
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(httpStatus)
	_, _ = writer.Write(payload)
}

func routingErrorHandler(ctx context.Context, mux *runtime.ServeMux, marshaler runtime.Marshaler, writer http.ResponseWriter, request *http.Request, httpStatus int) {
	code := codes.Internal
	switch httpStatus {
	case http.StatusBadRequest:
		code = codes.InvalidArgument
	case http.StatusNotFound:
		code = codes.NotFound
	case http.StatusMethodNotAllowed:
		code = codes.Unimplemented
	}
	errorHandler(ctx, mux, marshaler, writer, request, &runtime.HTTPStatusError{
		HTTPStatus: httpStatus,
		Err:        status.Error(code, http.StatusText(httpStatus)),
	})
}
