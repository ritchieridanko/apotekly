package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/ritchieridanko/apotekly/services/auth/internal/models"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	db "github.com/ritchieridanko/apotekly/services/shared/infra/database"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"go.opentelemetry.io/otel/trace"
)

type AuthDatabase interface {
	Create(ctx context.Context, data *models.CreateAuth) (a *models.Auth, err *ce.Error)
	GetByEmail(ctx context.Context, email string) (a *models.Auth, err *ce.Error)
	GetByID(ctx context.Context, authID uint64) (a *models.Auth, err *ce.Error)
	EmailExists(ctx context.Context, email string) (exists bool, err *ce.Error)
	UpdateEmail(ctx context.Context, authID uint64, newEmail string) (err *ce.Error)
	UpdatePassword(ctx context.Context, authID uint64, newPassword string) (err *ce.Error)
	UpdateRole(ctx context.Context, authID uint64, role constants.Role) (err *ce.Error)
	SetVerified(ctx context.Context, authID uint64) (a *models.Auth, err *ce.Error)
}

type authDatabase struct {
	database *db.Database
	tracer   trace.Tracer
}

func NewAuthDatabase(db *db.Database, t trace.Tracer) AuthDatabase {
	return &authDatabase{database: db, tracer: t}
}

func (d *authDatabase) Create(ctx context.Context, data *models.CreateAuth) (*models.Auth, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "CreateAuth", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		INSERT INTO auth
			(email, password, role, email_verified_at)
		VALUES
			($1, $2, $3, $4)
		RETURNING
			id, email, role, email_verified_at
	`

	var a models.Auth
	err := d.database.QueryOne(
		ctx, query,
		data.Email,
		data.Password,
		data.Role,
		data.EmailVerifiedAt,
	).Scan(
		&a.ID,
		&a.Email,
		&a.Role,
		&a.EmailVerifiedAt,
	)
	if err != nil {
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to create auth: %w", err),
		)
	}

	return &a, nil
}

func (d *authDatabase) GetByEmail(ctx context.Context, email string) (*models.Auth, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "GetAuthByEmail", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		SELECT
			id, email, password, role, email_verified_at
		FROM
			auth
		WHERE
			email = $1
			AND deleted_at IS NULL
	`
	if d.database.WithinTx(ctx) {
		query += " FOR UPDATE"
	}

	var a models.Auth
	err := d.database.QueryOne(
		ctx, query,
		email,
	).Scan(
		&a.ID,
		&a.Email,
		&a.Password,
		&a.Role,
		&a.EmailVerifiedAt,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to get auth by email: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return nil, ce.NewError(
				ce.CodeAuthNotFound,
				ce.MsgAuthNotFound,
				wrappedErr,
			)
		}
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return &a, nil
}

func (d *authDatabase) GetByID(ctx context.Context, authID uint64) (*models.Auth, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "GetAuthByID", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		SELECT
			id, email, password, role, email_verified_at
		FROM
			auth
		WHERE
			id = $1
			AND deleted_at IS NULL
	`
	if d.database.WithinTx(ctx) {
		query += " FOR UPDATE"
	}

	var a models.Auth
	err := d.database.QueryOne(
		ctx, query,
		authID,
	).Scan(
		&a.ID,
		&a.Email,
		&a.Password,
		&a.Role,
		&a.EmailVerifiedAt,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to get auth by id: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return nil, ce.NewError(
				ce.CodeAuthNotFound,
				ce.MsgAuthNotFound,
				wrappedErr,
			)
		}
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return &a, nil
}

func (d *authDatabase) EmailExists(ctx context.Context, email string) (bool, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "CheckEmailExists", constants.TraceAttrDatabase)
	defer span.End()

	query := "SELECT 1 FROM auth WHERE email = $1 AND deleted_at IS NULL"
	if d.database.WithinTx(ctx) {
		query += " FOR UPDATE"
	}

	var exists int
	err := d.database.QueryOne(
		ctx, query,
		email,
	).Scan(
		&exists,
	)
	if err != nil {
		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return false, nil
		}
		return false, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to check if email exists: %w", err),
		)
	}

	return true, nil
}

func (d *authDatabase) UpdateEmail(ctx context.Context, authID uint64, newEmail string) *ce.Error {
	ctx, span := d.tracer.Start(ctx, "UpdateEmail", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		UPDATE
			auth
		SET
			email = $2,
			email_changed_at = NOW(),
			updated_at = NOW()
		WHERE
			id = $1
			AND deleted_at IS NULL
	`

	err := d.database.Execute(
		ctx, query,
		authID,
		newEmail,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to update email: %w", err)

		if errors.Is(err, ce.ErrDBAffectNoRows) {
			return ce.NewError(
				ce.CodeAuthNotFound,
				ce.MsgAuthNotFound,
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

func (d *authDatabase) UpdatePassword(ctx context.Context, authID uint64, newPassword string) *ce.Error {
	ctx, span := d.tracer.Start(ctx, "UpdatePassword", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		UPDATE
			auth
		SET
			password = $2,
			password_changed_at = NOW(),
			updated_at = NOW()
		WHERE
			id = $1
			AND deleted_at IS NULL
	`

	err := d.database.Execute(
		ctx, query,
		authID,
		newPassword,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to update password: %w", err)

		if errors.Is(err, ce.ErrDBAffectNoRows) {
			return ce.NewError(
				ce.CodeAuthNotFound,
				ce.MsgAuthNotFound,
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

func (d *authDatabase) UpdateRole(ctx context.Context, authID uint64, role constants.Role) *ce.Error {
	ctx, span := d.tracer.Start(ctx, "UpdateRole", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		UPDATE
			auth
		SET
			role = $2,
			updated_at = NOW()
		WHERE
			id = $1
			AND deleted_at IS NULL
	`

	err := d.database.Execute(
		ctx, query,
		authID,
		role,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to update role: %w", err)

		if errors.Is(err, ce.ErrDBAffectNoRows) {
			return ce.NewError(
				ce.CodeAuthNotFound,
				ce.MsgAuthNotFound,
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

func (d *authDatabase) SetVerified(ctx context.Context, authID uint64) (*models.Auth, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "SetAuthVerified", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		UPDATE
			auth
		SET
			email_verified_at = NOW(),
			updated_at = NOW()
		WHERE
			id = $1
			AND deleted_at IS NULL
		RETURNING
			id, email, role, email_verified_at
	`

	var a models.Auth
	err := d.database.QueryOne(
		ctx, query,
		authID,
	).Scan(
		&a.ID,
		&a.Email,
		&a.Role,
		&a.EmailVerifiedAt,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to set auth verified: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return nil, ce.NewError(
				ce.CodeAuthNotFound,
				ce.MsgAuthNotFound,
				wrappedErr,
			)
		}
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return &a, nil
}
