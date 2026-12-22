package clients

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/gateway/internal/models"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/contract/apis/v1"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/types/known/emptypb"
)

var userLogField logger.Field = logger.NewField("service", "user")

type UserClient interface {
	CreateUser(ctx context.Context, req *models.CreateUserReq) (u *models.User, err *ce.Error)
	GetMe(ctx context.Context) (u *models.User, err *ce.Error)
	UpdateUser(ctx context.Context, req *models.UpdateUserReq) (u *models.User, err *ce.Error)
	UpdateUserAvatar(ctx context.Context, avatarURL string) (u *models.User, err *ce.Error)
}

type userClient struct {
	client apis.UserServiceClient
	tracer trace.Tracer
}

func NewUserClient(c apis.UserServiceClient, t trace.Tracer) UserClient {
	return &userClient{client: c, tracer: t}
}

func (c *userClient) CreateUser(ctx context.Context, req *models.CreateUserReq) (*models.User, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "CreateUser", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.CreateUser(
		ctx,
		&apis.CreateUserRequest{
			Name:      req.Name,
			Sex:       req.Sex,
			Birthdate: utils.ToTimestamp(req.Birthdate),
			Phone:     req.Phone,
		},
	)
	if err != nil {
		return nil, ce.ToError(err).Append(userLogField)
	}
	return c.toUser(resp.GetUser()), nil
}

func (c *userClient) GetMe(ctx context.Context) (*models.User, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "UserGetMe", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.GetMe(ctx, &emptypb.Empty{})
	if err != nil {
		return nil, ce.ToError(err).Append(userLogField)
	}
	return c.toUser(resp.GetUser()), nil
}

func (c *userClient) UpdateUser(ctx context.Context, req *models.UpdateUserReq) (*models.User, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "UpdateUser", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.UpdateUser(
		ctx,
		&apis.UpdateUserRequest{
			Name:      req.Name,
			Sex:       req.Sex,
			Birthdate: utils.ToTimestamp(req.Birthdate),
			Phone:     req.Phone,
		},
	)
	if err != nil {
		return nil, ce.ToError(err).Append(userLogField)
	}
	return c.toUser(resp.GetUser()), nil
}

func (c *userClient) UpdateUserAvatar(ctx context.Context, avatarURL string) (*models.User, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "UpdateUserAvatar", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.UpdateUserAvatar(
		ctx,
		&apis.UpdateUserAvatarRequest{
			AvatarUrl: avatarURL,
		},
	)
	if err != nil {
		return nil, ce.ToError(err).Append(userLogField)
	}
	return c.toUser(resp.GetUser()), nil
}

func (c *userClient) toUser(u *apis.User) *models.User {
	if u == nil {
		return nil
	}
	return &models.User{
		ID:        utils.ToUUID(u.GetId()),
		Name:      u.GetName(),
		Sex:       u.Sex,
		Birthdate: utils.ToTime(u.GetBirthdate()),
		Phone:     u.Phone,
		AvatarURL: u.AvatarUrl,
		CreatedAt: utils.ToTime(u.GetCreatedAt()),
	}
}
