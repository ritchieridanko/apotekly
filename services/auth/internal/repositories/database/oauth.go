package database

import (
	"context"
	"fmt"

	"github.com/ritchieridanko/apotekly/services/auth/internal/models"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	db "github.com/ritchieridanko/apotekly/services/shared/infra/database"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"go.opentelemetry.io/otel/trace"
)

type OAuthDatabase interface {
	Create(ctx context.Context, data *models.CreateOAuth) (err *ce.Error)
}

type oAuthDatabase struct {
	database *db.Database
	tracer   trace.Tracer
}

func NewOAuthDatabase(db *db.Database, t trace.Tracer) OAuthDatabase {
	return &oAuthDatabase{database: db, tracer: t}
}

func (d *oAuthDatabase) Create(ctx context.Context, data *models.CreateOAuth) *ce.Error {
	ctx, span := d.tracer.Start(ctx, "CreateOAuth", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		INSERT INTO oauth
			(auth_id, provider, subject)
		VALUES
			($1, $2, $3)
	`

	err := d.database.Execute(
		ctx, query,
		data.AuthID,
		data.Provider,
		data.Subject,
	)
	if err != nil {
		return ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to create oauth: %w", err),
		)
	}

	return nil
}
