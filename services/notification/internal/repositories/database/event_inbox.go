package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/ritchieridanko/apotekly/services/notification/internal/models"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	db "github.com/ritchieridanko/apotekly/services/shared/infra/database"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"go.opentelemetry.io/otel/trace"
)

type EventInboxDatabase interface {
	Create(ctx context.Context, data *models.CreateEventInbox) (err *ce.Error)
	Claim(ctx context.Context) (ei *models.EventInbox, err *ce.Error)
	Retry(ctx context.Context, params *models.RetryEventInboxP, data *models.RetryEventInboxD) (err *ce.Error)
	Complete(ctx context.Context, params *models.CompleteEventInbox) (err *ce.Error)
}

type eventInboxDatabase struct {
	database *db.Database
	tracer   trace.Tracer
}

func NewEventInboxDatabase(db *db.Database, t trace.Tracer) EventInboxDatabase {
	return &eventInboxDatabase{database: db, tracer: t}
}

func (d *eventInboxDatabase) Create(ctx context.Context, data *models.CreateEventInbox) *ce.Error {
	ctx, span := d.tracer.Start(ctx, "CreateEventInbox", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		INSERT INTO event_inbox
			(id, topic, payload)
		VALUES
			($1, $2, $3)
		ON CONFLICT
			(topic, id) DO NOTHING
		RETURNING
			id
	`

	var eventID uuid.UUID
	err := d.database.QueryOne(
		ctx, query,
		data.ID,
		data.Topic,
		data.Payload,
	).Scan(
		&eventID,
	)
	if err != nil {
		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return nil
		}
		return ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to create event inbox: %w", err),
		)
	}

	return nil
}

func (d *eventInboxDatabase) Claim(ctx context.Context) (*models.EventInbox, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "ClaimEventInbox", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		SELECT
			id, topic, payload, retry_count
		FROM
			event_inbox
		WHERE
			completed_at IS NULL
			AND next_retry_at <= NOW()
		ORDER BY
			next_retry_at,
			received_at
		LIMIT
			1
		FOR UPDATE SKIP LOCKED
	`

	var ei models.EventInbox
	err := d.database.QueryOne(
		ctx, query,
	).Scan(
		&ei.ID,
		&ei.Topic,
		&ei.Payload,
		&ei.RetryCount,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to claim event inbox: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return nil, ce.NewError(
				ce.CodeNoPendingEventInbox,
				ce.MsgNoPendingEventInbox,
				wrappedErr,
			)
		}
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return &ei, nil
}

func (d *eventInboxDatabase) Retry(ctx context.Context, params *models.RetryEventInboxP, data *models.RetryEventInboxD) *ce.Error {
	ctx, span := d.tracer.Start(ctx, "RetryEventInbox", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		UPDATE
			event_inbox
		SET
			retry_count = retry_count + 1,
			next_retry_at = $3,
			last_attempted_at = NOW(),
			last_error = $4
		WHERE
			topic = $1
			AND id = $2
	`

	err := d.database.Execute(
		ctx, query,
		params.Topic,
		params.EventID,
		data.NextRetryAt,
		data.Error,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to retry event inbox: %w", err)

		if errors.Is(err, ce.ErrDBAffectNoRows) {
			return ce.NewError(
				ce.CodeOrphanedEventInbox,
				ce.MsgOrphanedEventInbox,
				wrappedErr,
			)
		}
		return ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return nil
}

func (d *eventInboxDatabase) Complete(ctx context.Context, params *models.CompleteEventInbox) *ce.Error {
	ctx, span := d.tracer.Start(ctx, "CompleteEventInbox", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		UPDATE
			event_inbox
		SET
			completed_at = NOW()
		WHERE
			topic = $1
			AND id = $2
	`

	err := d.database.Execute(
		ctx, query,
		params.Topic,
		params.EventID,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to complete event inbox: %w", err)

		if errors.Is(err, ce.ErrDBAffectNoRows) {
			return ce.NewError(
				ce.CodeOrphanedEventInbox,
				ce.MsgOrphanedEventInbox,
				wrappedErr,
			)
		}
		return ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return nil
}
