package clients

import (
	"context"

	"github.com/google/uuid"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/contract/apis/v1"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"go.opentelemetry.io/otel/trace"
)

var userLogField logger.Field = logger.NewField("service", "user")

type UserClient interface {
	GetUserID(ctx context.Context, authID uint64) (userID uuid.UUID, err *ce.Error)
}

type userClient struct {
	client apis.UserServiceClient
	tracer trace.Tracer
}

func NewUserClient(c apis.UserServiceClient, t trace.Tracer) UserClient {
	return &userClient{client: c, tracer: t}
}

func (c *userClient) GetUserID(ctx context.Context, authID uint64) (uuid.UUID, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "GetUserID", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.GetUserID(
		ctx,
		&apis.GetUserIDRequest{
			AuthId: authID,
		},
	)
	if err != nil {
		return uuid.Nil, ce.ToError(err).Append(userLogField)
	}
	return utils.ToUUID(resp.GetUserId()), nil
}
