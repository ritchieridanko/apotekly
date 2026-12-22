package clients

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/contract/apis/v1"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"go.opentelemetry.io/otel/trace"
)

var addressLogField logger.Field = logger.NewField("service", "user.address")

type AddressClient interface {
	GetPrimaryAddressLocation(ctx context.Context, authID uint64) (location string, err *ce.Error)
}

type addressClient struct {
	client apis.AddressServiceClient
	tracer trace.Tracer
}

func NewAddressClient(c apis.AddressServiceClient, t trace.Tracer) AddressClient {
	return &addressClient{client: c, tracer: t}
}

func (c *addressClient) GetPrimaryAddressLocation(ctx context.Context, authID uint64) (string, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "GetPrimaryAddressLocation", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.GetPrimaryAddressLocation(
		ctx,
		&apis.GetPrimaryAddressLocationRequest{
			AuthId: authID,
		},
	)
	if err != nil {
		return "", ce.ToError(err).Append(addressLogField)
	}
	return resp.GetLocation(), nil
}
