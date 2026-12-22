package usecases

import (
	"context"
	"errors"
	"time"

	"github.com/ritchieridanko/apotekly/services/auth/internal/clients"
	"github.com/ritchieridanko/apotekly/services/auth/internal/models"
	"github.com/ritchieridanko/apotekly/services/auth/internal/repositories"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/infra/database"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/jwt"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"go.opentelemetry.io/otel/trace"
)

type SessionUsecase interface {
	CreateSession(ctx context.Context, req *models.CreateSessionReq) (at *models.AuthToken, err *ce.Error)
	GetSessionByRefreshToken(ctx context.Context, refreshToken string) (s *models.Session, err *ce.Error)
	RefreshSession(ctx context.Context, req *models.RefreshSessionReq) (at *models.AuthToken, err *ce.Error)
	RevokeSession(ctx context.Context, refreshToken string) (err *ce.Error)
	RevokeAllActiveSessions(ctx context.Context, authID uint64) (err *ce.Error)
}

type sessionUsecase struct {
	accessToken  time.Duration
	refreshToken time.Duration
	sr           repositories.SessionRepository
	pc           clients.PharmacyClient
	transactor   *database.Transactor
	jwt          *jwt.JWT
	tracer       trace.Tracer
}

func NewSessionUsecase(
	accessToken,
	refreshToken time.Duration,
	sr repositories.SessionRepository,
	pc clients.PharmacyClient,
	tx *database.Transactor,
	j *jwt.JWT,
	t trace.Tracer,
) SessionUsecase {
	return &sessionUsecase{
		accessToken:  accessToken,
		refreshToken: refreshToken,
		sr:           sr,
		pc:           pc,
		transactor:   tx,
		jwt:          j,
		tracer:       t,
	}
}

func (u *sessionUsecase) CreateSession(ctx context.Context, req *models.CreateSessionReq) (*models.AuthToken, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "CreateSession", constants.TraceAttrUsecase)
	defer span.End()

	authIDField := logger.NewField("auth_id", req.AuthID)

	// UUID Creation
	uuid := utils.GenerateUUID()

	var pharmacyID *string
	if req.Role == constants.RolePharmacy {
		// Pharmacy ID Fetching
		id, err := u.pc.GetPharmacyID(ctx, req.AuthID)
		if err != nil && err.Code() == ce.CodeNotFound {
			return nil, ce.NewError(
				ce.CodeRoleMismatch,
				ce.MsgInternalServer,
				err.Unwrap(),
				err.Append(
					authIDField,
				).Fields()...,
			)
		}
		if err != nil {
			return nil, err.Append(authIDField)
		}

		res := id.String()
		pharmacyID = &res
	}

	// JWT Creation
	now := time.Now().UTC()
	jwt, err := u.jwt.Generate(
		&jwt.Identity{
			AuthID:          req.AuthID,
			Role:            req.Role,
			IsEmailVerified: req.IsEmailVerified,
			PharmacyID:      pharmacyID,
		},
		&now,
	)
	if err != nil {
		return nil, ce.NewError(
			ce.CodeJWTGenerationFailed,
			ce.MsgInternalServer,
			err,
			authIDField,
		)
	}

	txErr := u.transactor.WithTx(ctx, func(ctx context.Context) *ce.Error {
		transportCtx := utils.CtxTransport(ctx)
		if transportCtx == nil {
			return ce.NewError(
				ce.CodeMissingContextValue,
				ce.MsgInternalServer,
				errors.New("transport missing from context"),
			)
		}

		// Active Session Revocation
		sessionID, err := u.sr.RevokeActive(
			ctx,
			&models.RevokeActiveSession{
				AuthID:    req.AuthID,
				IPAddress: transportCtx.IPAddress,
				UserAgent: transportCtx.UserAgent,
				ExpiresAt: now,
			},
		)
		if err != nil {
			return err
		}

		// Session Creation
		// NOTE: Set revoked session (if any) as parent session to maintain session lineage
		data := models.CreateSession{
			AuthID:       req.AuthID,
			RefreshToken: uuid.String(),
			IPAddress:    transportCtx.IPAddress,
			UserAgent:    transportCtx.UserAgent,
			ExpiresAt:    now.Add(u.refreshToken),
		}
		if invalidSessionID := uint64(0); sessionID != invalidSessionID {
			data.ParentID = &sessionID
		}
		return u.sr.Create(ctx, &data)
	})
	if txErr != nil {
		return nil, txErr.Append(authIDField)
	}

	return &models.AuthToken{
		AccessToken: &models.AccessToken{
			Token:      jwt,
			ExpiresInS: uint64(u.accessToken.Seconds()),
		},
		RefreshToken: &models.RefreshToken{
			Token:      uuid.String(),
			ExpiresInS: uint64(u.refreshToken.Seconds()),
		},
	}, nil
}

func (u *sessionUsecase) GetSessionByRefreshToken(ctx context.Context, refreshToken string) (*models.Session, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "GetSessionByRefreshToken", constants.TraceAttrUsecase)
	defer span.End()

	return u.sr.GetByRefreshToken(ctx, refreshToken)
}

func (u *sessionUsecase) RefreshSession(ctx context.Context, req *models.RefreshSessionReq) (*models.AuthToken, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "RefreshSession", constants.TraceAttrUsecase)
	defer span.End()

	authIDField := logger.NewField("auth_id", req.AuthID)

	// UUID Creation
	uuid := utils.GenerateUUID()

	var pharmacyID *string
	if req.Role == constants.RolePharmacy {
		// Pharmacy ID Fetching
		id, err := u.pc.GetPharmacyID(ctx, req.AuthID)
		if err != nil && err.Code() == ce.CodeNotFound {
			return nil, ce.NewError(
				ce.CodeRoleMismatch,
				ce.MsgInternalServer,
				err.Unwrap(),
				err.Append(
					authIDField,
				).Fields()...,
			)
		}
		if err != nil {
			return nil, err.Append(authIDField)
		}

		res := id.String()
		pharmacyID = &res
	}

	// JWT Creation
	now := time.Now().UTC()
	jwt, err := u.jwt.Generate(
		&jwt.Identity{
			AuthID:          req.AuthID,
			Role:            req.Role,
			IsEmailVerified: req.IsEmailVerified,
			PharmacyID:      pharmacyID,
		},
		&now,
	)
	if err != nil {
		return nil, ce.NewError(
			ce.CodeJWTGenerationFailed,
			ce.MsgInternalServer,
			err,
			authIDField,
		)
	}

	txErr := u.transactor.WithTx(ctx, func(ctx context.Context) *ce.Error {
		// Session Revocation
		s, err := u.sr.Revoke(
			ctx,
			&models.RevokeSession{
				RefreshToken: req.RefreshToken,
				ExpiresAt:    now,
			},
		)
		if err != nil {
			return err
		}
		if s.AuthID != req.AuthID {
			return ce.NewError(
				ce.CodeSessionNotOwned,
				ce.MsgInvalidSession,
				nil,
				logger.NewField("session_auth_id", s.AuthID),
			)
		}

		// Session Creation
		return u.sr.Create(
			ctx,
			&models.CreateSession{
				ParentID:     &s.ID,
				AuthID:       s.AuthID,
				RefreshToken: uuid.String(),
				IPAddress:    s.IPAddress,
				UserAgent:    s.UserAgent,
				ExpiresAt:    now.Add(u.refreshToken),
			},
		)
	})
	if txErr != nil {
		return nil, txErr.Append(authIDField)
	}

	return &models.AuthToken{
		AccessToken: &models.AccessToken{
			Token:      jwt,
			ExpiresInS: uint64(u.accessToken.Seconds()),
		},
		RefreshToken: &models.RefreshToken{
			Token:      uuid.String(),
			ExpiresInS: uint64(u.refreshToken.Seconds()),
		},
	}, nil
}

func (u *sessionUsecase) RevokeSession(ctx context.Context, refreshToken string) *ce.Error {
	ctx, span := u.tracer.Start(ctx, "RevokeSession", constants.TraceAttrUsecase)
	defer span.End()

	_, err := u.sr.Revoke(
		ctx,
		&models.RevokeSession{
			RefreshToken: refreshToken,
			ExpiresAt:    time.Now().UTC(),
		},
	)
	return err
}

func (u *sessionUsecase) RevokeAllActiveSessions(ctx context.Context, authID uint64) *ce.Error {
	ctx, span := u.tracer.Start(ctx, "RevokeAllActiveSessions", constants.TraceAttrUsecase)
	defer span.End()

	return u.sr.RevokeAllActive(
		ctx,
		&models.RevokeAllActiveSessions{
			AuthID:    authID,
			ExpiresAt: time.Now().UTC(),
		},
	)
}
