package middlewares

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"github.com/segmentio/kafka-go"
)

func Request() EventMiddleware {
	return func(next EventHandler) EventHandler {
		return func(ctx context.Context, msg kafka.Message) *ce.Error {
			ctx = context.WithValue(ctx, constants.CtxKeyRequestID, utils.EvtMsgRequestID(msg))
			return next(ctx, msg)
		}
	}
}
