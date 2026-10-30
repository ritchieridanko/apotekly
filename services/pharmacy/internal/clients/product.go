package clients

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/models"
	"github.com/ritchieridanko/apotekly/services/shared/contract/apis/v1"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/utils/ce"
)

var productServiceField logger.Field = logger.NewField("service", "product")

type ProductClient interface {
	UpdateLocations(ctx context.Context, req *models.UpdateLocationsReq) (err *ce.Error)
}

type productClient struct {
	client apis.ProductServiceClient
}

func NewProductClient(c apis.ProductServiceClient) ProductClient {
	return &productClient{client: c}
}

func (c *productClient) UpdateLocations(ctx context.Context, req *models.UpdateLocationsReq) *ce.Error {
	_, err := c.client.UpdateLocations(
		ctx,
		&apis.ProductUpdateLocationsRequest{
			PharmacyId: req.PharmacyID.String(),

			Latitude:  req.Latitude,
			Longitude: req.Longitude,
		},
	)
	if err != nil {
		return ce.ToError(
			err,
		).Append(
			productServiceField,
		)
	}
	return nil
}
