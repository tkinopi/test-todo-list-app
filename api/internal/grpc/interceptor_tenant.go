package grpcsvc

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/codes"
)

type ctxKey string
const tenantKey ctxKey = "tenant_id"

func TenantID(ctx context.Context) string {
	v, _ := ctx.Value(tenantKey).(string)
	return v
}

func TenantUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.InvalidArgument, "missing metadata")
		}
		tenant := ""
		if v := md.Get("x-tenant-id"); len(v) > 0 {
			tenant = v[0]
		}
		if tenant == "" {
			return nil, status.Error(codes.InvalidArgument, "missing x-tenant-id")
		}
		ctx = context.WithValue(ctx, tenantKey, tenant)
		return handler(ctx, req)
	}
}
