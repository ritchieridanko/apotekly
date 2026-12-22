package interceptors

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func Request(l *logger.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		// Check if Metadata exists
		md, exists := metadata.FromIncomingContext(ctx)
		if !exists {
			l.Error(
				ctx,
				"REQUEST NOT ACCEPTED",
				logger.NewField("method", info.FullMethod),
				logger.NewField("error_code", ce.CodeMissingMetadata),
			)

			return nil, status.Error(codes.Internal, ce.MsgInternalServer)
		}

		// Request ID Metadata
		if values := md.Get(constants.MDKeyRequestID); len(values) > 0 {
			ctx = context.WithValue(ctx, constants.CtxKeyRequestID, values[0])
		}

		// Transport Metadata
		var ip, ua string
		if values := md.Get(constants.MDKeyIPAddress); len(values) > 0 {
			ip = values[0]
		}
		if values := md.Get(constants.MDKeyUserAgent); len(values) > 0 {
			ua = values[0]
		}

		return handler(
			context.WithValue(
				ctx,
				constants.CtxKeyTransport,
				&utils.TransportContext{
					IPAddress: ip,
					UserAgent: ua,
				},
			),
			req,
		)
	}
}
