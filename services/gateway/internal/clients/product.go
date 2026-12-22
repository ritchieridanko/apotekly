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
)

var productLogField logger.Field = logger.NewField("service", "product")

type ProductClient interface {
	CreateProduct(ctx context.Context, req *models.CreateProductReq) (p *models.Product, err *ce.Error)
	GetProductBySlug(ctx context.Context, req *models.GetProductBySlugReq) (p *models.Product, err *ce.Error)
	UpdateProduct(ctx context.Context, req *models.UpdateProductReq) (p *models.Product, err *ce.Error)
	DeleteProduct(ctx context.Context, productID string) (err *ce.Error)
}

type productClient struct {
	client apis.ProductServiceClient
	tracer trace.Tracer
}

func NewProductClient(c apis.ProductServiceClient, t trace.Tracer) ProductClient {
	return &productClient{client: c, tracer: t}
}

func (c *productClient) CreateProduct(ctx context.Context, req *models.CreateProductReq) (*models.Product, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "CreateProduct", constants.TraceAttrClient)
	defer span.End()

	images := make([]*apis.ProductImageRequest, 0, len(req.Images))
	for _, image := range req.Images {
		images = append(images, c.toProductImageRequest(&image))
	}

	resp, err := c.client.CreateProduct(
		ctx,
		&apis.CreateProductRequest{
			BrandName:      req.BrandName,
			GenericName:    req.GenericName,
			Description:    req.Description,
			RequiresRx:     req.RequiresRX,
			DosageForm:     req.DosageForm,
			Strength:       req.Strength,
			PackUnit:       req.PackUnit,
			PackSize:       int32(req.PackSize),
			HeightCm:       req.HeightCM,
			LengthCm:       req.LengthCM,
			WidthCm:        req.WidthCM,
			WeightG:        req.WeightG,
			Price:          req.Price,
			Currency:       req.Currency,
			Quantity:       int32(req.Quantity),
			IsActive:       req.IsActive,
			ManufacturedBy: req.ManufacturedBy,
			ManufacturedIn: req.ManufacturedIn,
			RegAuthority:   req.RegAuthority,
			RegIdentifier:  req.RegIdentifier,
			Images:         images,
		},
	)
	if err != nil {
		return nil, ce.ToError(err).Append(productLogField)
	}
	return c.toProduct(resp.GetProduct()), nil
}

func (c *productClient) GetProductBySlug(ctx context.Context, req *models.GetProductBySlugReq) (*models.Product, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "GetProductBySlug", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.GetProductBySlug(
		ctx,
		&apis.GetProductBySlugRequest{
			ProductSlug:  req.ProductSlug,
			PharmacySlug: req.PharmacySlug,
		},
	)
	if err != nil {
		return nil, ce.ToError(err).Append(productLogField)
	}
	return c.toProduct(resp.GetProduct()), nil
}

func (c *productClient) UpdateProduct(ctx context.Context, req *models.UpdateProductReq) (*models.Product, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "UpdateProduct", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.UpdateProduct(
		ctx,
		&apis.UpdateProductRequest{
			ProductId: req.ProductID,

			BrandName:      req.BrandName,
			GenericName:    req.GenericName,
			Description:    req.Description,
			RequiresRx:     req.RequiresRX,
			DosageForm:     req.DosageForm,
			Strength:       req.Strength,
			PackUnit:       req.PackUnit,
			PackSize:       utils.ToInt32Ptr(req.PackSize),
			HeightCm:       req.HeightCM,
			LengthCm:       req.LengthCM,
			WidthCm:        req.WidthCM,
			WeightG:        req.WeightG,
			Price:          req.Price,
			Currency:       req.Currency,
			Quantity:       utils.ToInt32Ptr(req.Quantity),
			ManufacturedBy: req.ManufacturedBy,
			ManufacturedIn: req.ManufacturedIn,
			RegAuthority:   req.RegAuthority,
			RegIdentifier:  req.RegIdentifier,
		},
	)
	if err != nil {
		return nil, ce.ToError(err).Append(productLogField)
	}
	return c.toProduct(resp.GetProduct()), nil
}

func (c *productClient) DeleteProduct(ctx context.Context, productID string) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "DeleteProduct", constants.TraceAttrClient)
	defer span.End()

	_, err := c.client.DeleteProduct(
		ctx,
		&apis.DeleteProductRequest{
			ProductId: productID,
		},
	)
	if err != nil {
		return ce.ToError(err).Append(productLogField)
	}
	return nil
}

func (c *productClient) toProduct(p *apis.Product) *models.Product {
	if p == nil {
		return nil
	}

	images := make([]models.ProductImage, 0, len(p.GetImages()))
	for _, image := range p.GetImages() {
		if image == nil {
			continue
		}

		images = append(images, *c.toProductImage(image))
	}

	return &models.Product{
		ID:             utils.ToUUID(p.GetId()),
		PharmacyID:     utils.ToUUID(p.GetPharmacyId()),
		BrandName:      p.GetBrandName(),
		GenericName:    p.GetGenericName(),
		Slug:           p.GetSlug(),
		Description:    p.Description,
		RequiresRX:     p.GetRequiresRx(),
		DosageForm:     p.GetDosageForm(),
		Strength:       p.Strength,
		PackUnit:       p.GetPackUnit(),
		PackSize:       int(p.GetPackSize()),
		HeightCM:       p.GetHeightCm(),
		LengthCM:       p.GetLengthCm(),
		WidthCM:        p.GetWidthCm(),
		WeightG:        p.GetWeightG(),
		Price:          p.GetPrice(),
		Currency:       p.GetCurrency(),
		Quantity:       int(p.GetQuantity()),
		IsActive:       p.GetIsActive(),
		ManufacturedBy: p.GetManufacturedBy(),
		ManufacturedIn: p.GetManufacturedIn(),
		RegAuthority:   p.GetRegAuthority(),
		RegIdentifier:  p.GetRegIdentifier(),
		Images:         images,
		CreatedAt:      utils.ToTime(p.GetCreatedAt()),
	}
}

func (c *productClient) toProductImage(pi *apis.ProductImage) *models.ProductImage {
	if pi == nil {
		return nil
	}
	return &models.ProductImage{
		ID:        utils.ToUUID(pi.GetId()),
		Name:      pi.GetName(),
		ImageURL:  pi.GetImageUrl(),
		AltText:   pi.AltText,
		SortOrder: int16(pi.GetSortOrder()),
	}
}

func (c *productClient) toProductImageRequest(req *models.ProductImageReq) *apis.ProductImageRequest {
	if req == nil {
		return nil
	}
	return &apis.ProductImageRequest{
		Name:     req.Name,
		ImageUrl: req.ImageURL,
		AltText:  req.AltText,
	}
}
