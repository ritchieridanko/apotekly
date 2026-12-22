package subscriber

import (
	"context"
	"errors"
	"fmt"

	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type Subscriber struct {
	reader *kafka.Reader
	logger *logger.Logger
	tracer trace.Tracer
}

func NewSubscriber(r *kafka.Reader, l *logger.Logger, t trace.Tracer) *Subscriber {
	return &Subscriber{reader: r, logger: l, tracer: t}
}

func (s *Subscriber) Listen(ctx context.Context, handler func(context.Context, kafka.Message) *ce.Error) error {
	topic := s.reader.Config().Topic
	partition := s.reader.Config().Partition

	for {
		// Event Fetching
		msg, err := s.reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return fmt.Errorf(
					"failed to fetch message (topic=%s, partition=%d): %w",
					topic, partition, err,
				)
			}

			s.logger.Error(
				ctx,
				"EVENT FETCHING ERROR",
				logger.NewField("topic", topic),
				logger.NewField("partition", partition),
				logger.NewField("error_code", ce.CodeEventFetchingFailed),
				logger.NewField("error", err),
			)

			continue
		}

		// Event Processing
		s.process(ctx, msg, handler)
	}
}

func (s *Subscriber) process(ctx context.Context, msg kafka.Message, handler func(context.Context, kafka.Message) *ce.Error) {
	ctx, span := s.tracer.Start(
		otel.GetTextMapPropagator().Extract(
			ctx,
			utils.EvtHeader(msg.Headers),
		),
		"ConsumeMessage",
		constants.TraceAttrSubscriber,
		trace.WithAttributes(
			attribute.String("topic", msg.Topic),
		),
	)
	defer span.End()

	// Event Handling
	if err := handler(ctx, msg); err != nil {
		return
	}

	// Event Committing
	if err := s.reader.CommitMessages(ctx, msg); err != nil {
		s.logger.Error(
			ctx,
			"EVENT COMMITTING ERROR",
			logger.NewField("topic", msg.Topic),
			logger.NewField("partition", msg.Partition),
			logger.NewField("error_code", ce.CodeEventCommittingFailed),
			logger.NewField("error", err),
		)
	}
}

func (s *Subscriber) Topic() string {
	return s.reader.Config().Topic
}
