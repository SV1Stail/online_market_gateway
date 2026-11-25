package onlinemarket

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"

	marketv1 "github.com/SV1Stail/online_market/contracts/gen/online_market/v1"
)

// RegisterHandlers attaches online_market HTTP routes generated from that
// service's protobuf contracts. Proto sources stay in online_market.
func RegisterHandlers(ctx context.Context, mux *runtime.ServeMux, connection *grpc.ClientConn) error {
	registrations := []func(context.Context, *runtime.ServeMux, *grpc.ClientConn) error{
		marketv1.RegisterCatalogServiceHandler,
		marketv1.RegisterCartServiceHandler,
		marketv1.RegisterOrderServiceHandler,
		marketv1.RegisterAdminAuthServiceHandler,
		marketv1.RegisterAdminCatalogServiceHandler,
		marketv1.RegisterAdminOrderServiceHandler,
	}
	for _, register := range registrations {
		if err := register(ctx, mux, connection); err != nil {
			return err
		}
	}
	return nil
}
