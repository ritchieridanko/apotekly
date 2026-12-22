package clients

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/contract/apis/v1"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"go.opentelemetry.io/otel/trace"
)

var authLogField logger.Field = logger.NewField("service", "auth")

type AuthClient interface {
	SetRolePharmacy(ctx context.Context, authID uint64) (err *ce.Error)
}

type authClient struct {
	client apis.AuthServiceClient
	tracer trace.Tracer
}

func NewAuthClient(c apis.AuthServiceClient, t trace.Tracer) AuthClient {
	return &authClient{client: c, tracer: t}
}

func (c *authClient) SetRolePharmacy(ctx context.Context, authID uint64) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "SetRolePharmacy", constants.TraceAttrClient)
	defer span.End()

	_, err := c.client.SetRolePharmacy(
		ctx,
		&apis.SetRolePharmacyRequest{
			AuthId: authID,
		},
	)
	if err != nil {
		return ce.ToError(err).Append(authLogField)
	}
	return nil
}
