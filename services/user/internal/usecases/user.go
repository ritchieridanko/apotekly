package usecases

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/infra/storage"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"github.com/ritchieridanko/apotekly/services/shared/libs/validator"
	"github.com/ritchieridanko/apotekly/services/user/internal/models"
	"github.com/ritchieridanko/apotekly/services/user/internal/repositories"
	"go.opentelemetry.io/otel/trace"
)

type UserUsecase interface {
	CreateUser(ctx context.Context, req *models.CreateUserReq) (u *models.User, err *ce.Error)
	GetUserID(ctx context.Context, authID uint64) (userID uuid.UUID, err *ce.Error)
	GetMe(ctx context.Context) (u *models.User, err *ce.Error)
	UpdateUser(ctx context.Context, req *models.UpdateUserReq) (u *models.User, err *ce.Error)
	UpdateUserAvatar(ctx context.Context, avatarURL string) (u *models.User, err *ce.Error)
}

type userUsecase struct {
	ur        repositories.UserRepository
	storage   *storage.Storage
	validator *validator.Validator
	logger    *logger.Logger
	tracer    trace.Tracer
}

func NewUserUsecase(
	ur repositories.UserRepository,
	s *storage.Storage,
	v *validator.Validator,
	l *logger.Logger,
	t trace.Tracer,
) UserUsecase {
	return &userUsecase{
		ur:        ur,
		storage:   s,
		validator: v,
		logger:    l,
		tracer:    t,
	}
}

func (u *userUsecase) CreateUser(ctx context.Context, req *models.CreateUserReq) (*models.User, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "CreateUser", constants.TraceAttrUsecase)
	defer span.End()

	authCtx := utils.CtxAuth(ctx)
	if authCtx == nil {
		return nil, ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		)
	}

	authIDField := logger.NewField("auth_id", authCtx.AuthID)

	// Data Normalization
	name := strings.TrimSpace(req.Name)
	sex := utils.ToLowerPtr(utils.TrimSpacePtr(req.Sex))
	phone := utils.TrimSpacePtr(req.Phone)

	// Data Validation
	if ok, why := u.validator.Name(name, "Name"); !ok {
		return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
	}
	if sex != nil {
		if ok, why := u.validator.Sex(*sex); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if req.Birthdate != nil {
		if ok, why := u.validator.Birthdate(*req.Birthdate); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if phone != nil {
		if ok, why := u.validator.Phone(*phone); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}

	// User Creation
	user, err := u.ur.Create(
		ctx,
		&models.CreateUser{
			AuthID:    authCtx.AuthID,
			Name:      name,
			Sex:       sex,
			Birthdate: req.Birthdate,
			Phone:     phone,
		},
	)
	if err != nil {
		return nil, err.Append(authIDField)
	}

	return user, nil
}

func (u *userUsecase) GetUserID(ctx context.Context, authID uint64) (uuid.UUID, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "GetUserID", constants.TraceAttrUsecase)
	defer span.End()

	return u.ur.GetID(ctx, authID)
}

func (u *userUsecase) GetMe(ctx context.Context) (*models.User, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "UserGetMe", constants.TraceAttrUsecase)
	defer span.End()

	authCtx := utils.CtxAuth(ctx)
	if authCtx == nil {
		return nil, ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		)
	}

	authIDField := logger.NewField("auth_id", authCtx.AuthID)

	// User Fetching
	user, err := u.ur.GetByAuthID(ctx, authCtx.AuthID)
	if err != nil {
		return nil, err.Append(authIDField)
	}
	if user.AvatarKey != nil {
		// Avatar URL Building
		url, err := u.storage.BuildImageURL(*user.AvatarKey)
		if err != nil {
			return nil, ce.NewError(ce.CodeStorageURLBuildingFailed, ce.MsgInternalServer, err)
		}

		user.AvatarURL = &url
	}

	return user, nil
}

func (u *userUsecase) UpdateUser(ctx context.Context, req *models.UpdateUserReq) (*models.User, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "UpdateUser", constants.TraceAttrUsecase)
	defer span.End()

	authCtx := utils.CtxAuth(ctx)
	if authCtx == nil {
		return nil, ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		)
	}

	authIDField := logger.NewField("auth_id", authCtx.AuthID)

	// Data Normalization
	name := utils.TrimSpacePtr(req.Name)
	sex := utils.ToLowerPtr(utils.TrimSpacePtr(req.Sex))
	phone := utils.TrimSpacePtr(req.Phone)

	// Data Validation
	if name != nil {
		if ok, why := u.validator.Name(*name, "Name"); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if sex != nil {
		if ok, why := u.validator.Sex(*sex); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if req.Birthdate != nil {
		if ok, why := u.validator.Birthdate(*req.Birthdate); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if phone != nil {
		if ok, why := u.validator.Phone(*phone); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}

	// User Update
	user, err := u.ur.Update(
		ctx,
		authCtx.AuthID,
		&models.UpdateUser{
			Name:      name,
			Sex:       sex,
			Birthdate: req.Birthdate,
			Phone:     phone,
		},
	)
	if err != nil {
		return nil, err.Append(authIDField)
	}
	if user.AvatarKey != nil {
		// Avatar URL Building
		url, err := u.storage.BuildImageURL(*user.AvatarKey)
		if err != nil {
			return nil, ce.NewError(ce.CodeStorageURLBuildingFailed, ce.MsgInternalServer, err)
		}

		user.AvatarURL = &url
	}

	return user, nil
}

func (u *userUsecase) UpdateUserAvatar(ctx context.Context, avatarURL string) (*models.User, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "UpdateUserAvatar", constants.TraceAttrUsecase)
	defer span.End()

	authCtx := utils.CtxAuth(ctx)
	if authCtx == nil {
		return nil, ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		)
	}

	authIDField := logger.NewField("auth_id", authCtx.AuthID)

	// Data Normalization
	url := strings.TrimSpace(avatarURL)

	// Data Validation
	if ok, why := u.validator.StorageURL(url); !ok {
		return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
	}

	// User ID Fetching
	userID, err := u.ur.GetID(ctx, authCtx.AuthID)
	if err != nil {
		return nil, err.Append(authIDField)
	}

	// URL Public ID Extraction
	publicID, extErr := u.storage.ExtractPublicID(url, constants.StorageFilePathTempImages)
	if extErr != nil {
		return nil, ce.NewError(
			ce.CodeInvalidPayload,
			ce.MsgInvalidPayload,
			extErr,
			authIDField,
		)
	}

	// Image File Renaming
	res, renameErr := u.storage.Rename(
		ctx,
		publicID,
		"users/avatars/"+userID.String(),
		true,
		true,
	)
	if renameErr != nil {
		return nil, ce.NewError(
			ce.CodeStorageFileRenamingFailed,
			ce.MsgInternalServer,
			renameErr,
			authIDField,
		)
	}

	// User Avatar Update
	user, err := u.ur.UpdateAvatarKey(ctx, authCtx.AuthID, res.PublicID)
	if err != nil {
		return nil, err.Append(authIDField)
	}
	if user.AvatarKey != nil {
		// Avatar URL Building
		url, err := u.storage.BuildImageURL(*user.AvatarKey)
		if err != nil {
			return nil, ce.NewError(ce.CodeStorageURLBuildingFailed, ce.MsgInternalServer, err)
		}

		user.AvatarURL = &url
	}

	return user, nil
}
