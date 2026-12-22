package publisher

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/proto"
)

type Publisher struct {
	writer *kafka.Writer
	tracer trace.Tracer
}

func NewPublisher(w *kafka.Writer, t trace.Tracer) *Publisher {
	return &Publisher{writer: w, tracer: t}
}

func (p *Publisher) Publish(ctx context.Context, key string, msg proto.Message) error {
	ctx, span := p.tracer.Start(ctx, "PublishEvent:"+p.Topic(), constants.TraceAttrPublisher)
	defer span.End()

	value, err := proto.Marshal(msg)
	if err != nil {
		return err
	}
	return p.writer.WriteMessages(
		ctx,
		kafka.Message{
			Key:     []byte(key),
			Value:   value,
			Headers: utils.NewEvtHeader(ctx),
		},
	)
}

func (p *Publisher) Topic() string {
	return p.writer.Topic
}
