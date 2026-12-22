package middlewares

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/segmentio/kafka-go"
)

type EventHandler func(context.Context, kafka.Message) *ce.Error
type EventMiddleware func(EventHandler) EventHandler
