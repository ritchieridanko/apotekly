package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/ritchieridanko/apotekly/services/product/internal/models"
	"github.com/ritchieridanko/apotekly/services/product/internal/repositories/database"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
)

type ProductRepository interface {
	Create(ctx context.Context, data *models.CreateProduct) (p *models.Product, err *ce.Error)
	GetPharmacyID(ctx context.Context, productID uuid.UUID) (pharmacyID uuid.UUID, err *ce.Error)
	GetCurrency(ctx context.Context, productID uuid.UUID) (currency string, err *ce.Error)
	GetBySlug(ctx context.Context, params *models.GetProductBySlug) (p *models.Product, err *ce.Error)
	Update(ctx context.Context, params *models.UpdateProductP, data *models.UpdateProductD) (p *models.Product, err *ce.Error)
	UpdateLocations(ctx context.Context, pharmacyID uuid.UUID, data *models.UpdateProductLocations) (err *ce.Error)
	Delete(ctx context.Context, params *models.DeleteProduct) (err *ce.Error)
}

type productRepository struct {
	database database.ProductDatabase
}

func NewProductRepository(db database.ProductDatabase) ProductRepository {
	return &productRepository{database: db}
}

func (r *productRepository) Create(ctx context.Context, data *models.CreateProduct) (*models.Product, *ce.Error) {
	return r.database.Create(ctx, data)
}

func (r *productRepository) GetPharmacyID(ctx context.Context, productID uuid.UUID) (uuid.UUID, *ce.Error) {
	return r.database.GetPharmacyID(ctx, productID)
}

func (r *productRepository) GetCurrency(ctx context.Context, productID uuid.UUID) (string, *ce.Error) {
	return r.database.GetCurrency(ctx, productID)
}

func (r *productRepository) GetBySlug(ctx context.Context, params *models.GetProductBySlug) (*models.Product, *ce.Error) {
	return r.database.GetBySlug(ctx, params)
}

func (r *productRepository) Update(ctx context.Context, params *models.UpdateProductP, data *models.UpdateProductD) (*models.Product, *ce.Error) {
	return r.database.Update(ctx, params, data)
}

func (r *productRepository) UpdateLocations(ctx context.Context, pharmacyID uuid.UUID, data *models.UpdateProductLocations) *ce.Error {
	return r.database.UpdateLocations(ctx, pharmacyID, data)
}

func (r *productRepository) Delete(ctx context.Context, params *models.DeleteProduct) *ce.Error {
	return r.database.Delete(ctx, params)
}
