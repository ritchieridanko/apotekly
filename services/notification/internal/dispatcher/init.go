package dispatcher

import (
	"context"
	"time"

	"github.com/ritchieridanko/apotekly/services/notification/internal/models"
	"github.com/ritchieridanko/apotekly/services/notification/internal/repositories"
	"github.com/ritchieridanko/apotekly/services/notification/internal/usecases"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/infra/database"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const maxRetryBackoff time.Duration = 2 * time.Minute

type Dispatcher struct {
	au         usecases.AuthUsecase
	eir        repositories.EventInboxRepository
	transactor *database.Transactor
	tracer     trace.Tracer
}

func Init(
	au usecases.AuthUsecase,
	eir repositories.EventInboxRepository,
	tx *database.Transactor,
	t trace.Tracer,
) *Dispatcher {
	return &Dispatcher{au: au, eir: eir, transactor: tx, tracer: t}
}

func (d *Dispatcher) Dispatch(ctx context.Context) *ce.Error {
	return d.transactor.WithTx(ctx, func(ctx context.Context) *ce.Error {
		// Event Claiming
		ei, err := d.eir.Claim(ctx)
		if err != nil {
			return err
		}

		ctx, span := d.tracer.Start(
			ctx,
			"ProcessEventInbox",
			constants.TraceAttrDispatcher,
			trace.WithAttributes(
				attribute.String("topic", ei.Topic),
				attribute.Int("retry_count", ei.RetryCount),
			),
		)
		defer span.End()

		evtFields := []logger.Field{
			logger.NewField("event_id", ei.ID.String()),
			logger.NewField("event_topic", ei.Topic),
		}

		// Event Processing
		err = d.processEvent(ctx, ei)

		// Set retrying if Event Processing fails
		if err != nil {
			backoff := min(
				time.Second*time.Duration(1<<ei.RetryCount),
				maxRetryBackoff,
			)

			retryErr := d.eir.Retry(
				ctx,
				&models.RetryEventInboxP{
					EventID: ei.ID,
					Topic:   ei.Topic,
				},
				&models.RetryEventInboxD{
					NextRetryAt: time.Now().UTC().Add(backoff),
					Error:       err.Error(),
				},
			)
			if retryErr != nil {
				return retryErr.Append(evtFields...)
			}

			return err.Append(evtFields...)
		}

		// Set completed if Event Processing is OK
		err = d.eir.Complete(
			ctx,
			&models.CompleteEventInbox{
				EventID: ei.ID,
				Topic:   ei.Topic,
			},
		)
		if err != nil {
			return err.Append(evtFields...)
		}
		return nil
	})
}

func (d *Dispatcher) processEvent(ctx context.Context, ei *models.EventInbox) *ce.Error {
	switch ei.Topic {
	case constants.EvtTopicAC:
		data, err := utils.FromJSONRawMessage[models.EventAC](ei.Payload)
		if err != nil {
			return ce.NewError(ce.CodeJSONUnmarshallingFailed, ce.MsgInternalServer, err)
		}
		return d.au.ProcessEventAC(ctx, data)
	case constants.EvtTopicAECR:
		data, err := utils.FromJSONRawMessage[models.EventAECR](ei.Payload)
		if err != nil {
			return ce.NewError(ce.CodeJSONUnmarshallingFailed, ce.MsgInternalServer, err)
		}
		return d.au.ProcessEventAECR(ctx, ei.Topic, data)
	case constants.EvtTopicAEVR:
		data, err := utils.FromJSONRawMessage[models.EventAEVR](ei.Payload)
		if err != nil {
			return ce.NewError(ce.CodeJSONUnmarshallingFailed, ce.MsgInternalServer, err)
		}
		return d.au.ProcessEventAEVR(ctx, data)
	case constants.EvtTopicAPRR:
		data, err := utils.FromJSONRawMessage[models.EventAPRR](ei.Payload)
		if err != nil {
			return ce.NewError(ce.CodeJSONUnmarshallingFailed, ce.MsgInternalServer, err)
		}
		return d.au.ProcessEventAPRR(ctx, data)
	default:
		return ce.NewError(ce.CodeEventTopicNotRegistered, ce.MsgInternalServer, nil)
	}
}
