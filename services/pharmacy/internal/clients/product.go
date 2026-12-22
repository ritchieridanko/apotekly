package clients

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/models"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/contract/apis/v1"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"go.opentelemetry.io/otel/trace"
)

var productLogField logger.Field = logger.NewField("service", "product")

type ProductClient interface {
	UpdateProductLocations(ctx context.Context, req *models.UpdateProductLocationsReq) (err *ce.Error)
}

type productClient struct {
	client apis.ProductServiceClient
	tracer trace.Tracer
}

func NewProductClient(c apis.ProductServiceClient, t trace.Tracer) ProductClient {
	return &productClient{client: c, tracer: t}
}

func (c *productClient) UpdateProductLocations(ctx context.Context, req *models.UpdateProductLocationsReq) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "UpdateProductLocations", constants.TraceAttrClient)
	defer span.End()

	_, err := c.client.UpdateProductLocations(
		ctx,
		&apis.UpdateProductLocationsRequest{
			PharmacyId: req.PharmacyID.String(),

			Latitude:  req.Latitude,
			Longitude: req.Longitude,
		},
	)
	if err != nil {
		return ce.ToError(err).Append(productLogField)
	}
	return nil
}
