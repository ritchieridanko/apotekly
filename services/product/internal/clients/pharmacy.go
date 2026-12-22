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
	GetPharmacyIDBySlug(ctx context.Context, slug string) (pharmacyID uuid.UUID, err *ce.Error)
	GetPharmacyStatus(ctx context.Context, authID uint64) (status string, err *ce.Error)
	GetPharmacyStatusAndLocation(ctx context.Context, authID uint64) (status, location string, err *ce.Error)
}

type pharmacyClient struct {
	client apis.PharmacyServiceClient
	tracer trace.Tracer
}

func NewPharmacyClient(c apis.PharmacyServiceClient, t trace.Tracer) PharmacyClient {
	return &pharmacyClient{client: c, tracer: t}
}

func (c *pharmacyClient) GetPharmacyIDBySlug(ctx context.Context, slug string) (uuid.UUID, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "GetPharmacyIDBySlug", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.GetPharmacyIDBySlug(
		ctx,
		&apis.GetPharmacyIDBySlugRequest{
			Slug: slug,
		},
	)
	if err != nil {
		return uuid.Nil, ce.ToError(err).Append(pharmacyLogField)
	}
	return utils.ToUUID(resp.GetPharmacyId()), nil
}

func (c *pharmacyClient) GetPharmacyStatus(ctx context.Context, authID uint64) (string, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "GetPharmacyStatus", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.GetPharmacyStatus(
		ctx,
		&apis.GetPharmacyStatusRequest{
			AuthId: authID,
		},
	)
	if err != nil {
		return "", ce.ToError(err).Append(pharmacyLogField)
	}
	return resp.GetStatus(), nil
}

func (c *pharmacyClient) GetPharmacyStatusAndLocation(ctx context.Context, authID uint64) (string, string, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "GetPharmacyStatusAndLocation", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.GetPharmacyStatusAndLocation(
		ctx,
		&apis.GetPharmacyStatusAndLocationRequest{
			AuthId: authID,
		},
	)
	if err != nil {
		return "", "", ce.ToError(err).Append(pharmacyLogField)
	}
	return resp.GetStatus(), resp.GetLocation(), nil
}
