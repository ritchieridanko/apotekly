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

var pharmacyLogField logger.Field = logger.NewField("service", "pharmacy")

type PharmacyClient interface {
	GetPharmacyID(ctx context.Context, authID uint64) (pharmacyID uuid.UUID, err *ce.Error)
}

type pharmacyClient struct {
	client apis.PharmacyServiceClient
	tracer trace.Tracer
}

func NewPharmacyClient(c apis.PharmacyServiceClient, t trace.Tracer) PharmacyClient {
	return &pharmacyClient{client: c, tracer: t}
}

func (c *pharmacyClient) GetPharmacyID(ctx context.Context, authID uint64) (uuid.UUID, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "GetPharmacyID", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.GetPharmacyID(
		ctx,
		&apis.GetPharmacyIDRequest{
			AuthId: authID,
		},
	)
	if err != nil {
		return uuid.Nil, ce.ToError(err).Append(pharmacyLogField)
	}
	return utils.ToUUID(resp.GetPharmacyId()), nil
}
