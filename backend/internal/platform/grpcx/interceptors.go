package grpcx

import (
	"context"
	"log/slog"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/stats"
	"google.golang.org/grpc/status"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/reqid"
)

const healthMethodPrefix = "/grpc.health.v1.Health/"

func traceRPC(info *stats.RPCTagInfo) bool {
	return !strings.HasPrefix(info.FullMethodName, healthMethodPrefix)
}

// copyRequestID puts x-request-id from incoming metadata onto ctx. A missing
// or malformed value is replaced so domain logs always have a request_id.
func copyRequestID(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	incoming := ""
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if vals := md.Get(reqid.MetadataKey); len(vals) > 0 {
			incoming = vals[0]
		}
	}
	return handler(reqid.WithContext(ctx, reqid.Choose(incoming)), req)
}

func recoverUnary(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.ErrorContext(ctx, "grpc panic", "method", info.FullMethod, "panic", rec)
				err = status.Error(codes.Internal, "internal error") //nolint:wrapcheck // gRPC status must stay a status error
			}
		}()
		return handler(ctx, req)
	}
}
