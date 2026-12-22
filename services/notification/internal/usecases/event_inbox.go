package usecases

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/notification/internal/models"
	"github.com/ritchieridanko/apotekly/services/notification/internal/repositories"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"go.opentelemetry.io/otel/trace"
)

type EventInboxUsecase interface {
	StoreEvent(ctx context.Context, data *models.Event) (err *ce.Error)
}

type eventInboxUsecase struct {
	eir    repositories.EventInboxRepository
	tracer trace.Tracer
}

func NewEventInboxUsecase(eir repositories.EventInboxRepository, t trace.Tracer) EventInboxUsecase {
	return &eventInboxUsecase{eir: eir, tracer: t}
}

func (u *eventInboxUsecase) StoreEvent(ctx context.Context, data *models.Event) *ce.Error {
	ctx, span := u.tracer.Start(ctx, "StoreEvent", constants.TraceAttrUsecase)
	defer span.End()

	return u.eir.Create(
		ctx,
		&models.CreateEventInbox{
			ID:      data.ID,
			Topic:   data.Topic,
			Payload: data.Payload,
		},
	)
}
