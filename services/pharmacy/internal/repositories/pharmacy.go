package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/models"
	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/repositories/database"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
)

type PharmacyRepository interface {
	Create(ctx context.Context, data *models.CreatePharmacy) (p *models.Pharmacy, err *ce.Error)
	GetID(ctx context.Context, authID uint64) (pharmacyID uuid.UUID, err *ce.Error)
	GetIDBySlug(ctx context.Context, slug string) (pharmacyID uuid.UUID, err *ce.Error)
	GetStatus(ctx context.Context, authID uint64) (status string, err *ce.Error)
	GetStatusAndLocation(ctx context.Context, authID uint64) (status, location string, err *ce.Error)
	GetBySlug(ctx context.Context, slug string) (p *models.Pharmacy, err *ce.Error)
	GetByAuthID(ctx context.Context, authID uint64) (p *models.Pharmacy, err *ce.Error)
	GetAll(ctx context.Context, params *models.GetAllPharmacies) (pss []models.PharmacySummary, nextCursor string, hasMore bool, err *ce.Error)
	Update(ctx context.Context, authID uint64, data *models.UpdatePharmacy) (p *models.Pharmacy, err *ce.Error)
	UpdateAvatarKey(ctx context.Context, authID uint64, avatarKey string) (p *models.Pharmacy, err *ce.Error)
	UpdateBannerKey(ctx context.Context, authID uint64, bannerKey string) (p *models.Pharmacy, err *ce.Error)
	SetVerified(ctx context.Context, pharmacyID uuid.UUID, data *models.SetPharmacyVerified) (err *ce.Error)
}

type pharmacyRepository struct {
	database database.PharmacyDatabase
}

func NewPharmacyRepository(db database.PharmacyDatabase) PharmacyRepository {
	return &pharmacyRepository{database: db}
}

func (r *pharmacyRepository) Create(ctx context.Context, data *models.CreatePharmacy) (*models.Pharmacy, *ce.Error) {
	return r.database.Create(ctx, data)
}

func (r *pharmacyRepository) GetID(ctx context.Context, authID uint64) (uuid.UUID, *ce.Error) {
	return r.database.GetID(ctx, authID)
}

func (r *pharmacyRepository) GetIDBySlug(ctx context.Context, slug string) (uuid.UUID, *ce.Error) {
	return r.database.GetIDBySlug(ctx, slug)
}

func (r *pharmacyRepository) GetStatus(ctx context.Context, authID uint64) (string, *ce.Error) {
	return r.database.GetStatus(ctx, authID)
}

func (r *pharmacyRepository) GetStatusAndLocation(ctx context.Context, authID uint64) (string, string, *ce.Error) {
	return r.database.GetStatusAndLocation(ctx, authID)
}

func (r *pharmacyRepository) GetBySlug(ctx context.Context, slug string) (*models.Pharmacy, *ce.Error) {
	return r.database.GetBySlug(ctx, slug)
}

func (r *pharmacyRepository) GetByAuthID(ctx context.Context, authID uint64) (*models.Pharmacy, *ce.Error) {
	return r.database.GetByAuthID(ctx, authID)
}

func (r *pharmacyRepository) GetAll(ctx context.Context, params *models.GetAllPharmacies) ([]models.PharmacySummary, string, bool, *ce.Error) {
	return r.database.GetAll(ctx, params)
}

func (r *pharmacyRepository) Update(ctx context.Context, authID uint64, data *models.UpdatePharmacy) (*models.Pharmacy, *ce.Error) {
	return r.database.Update(ctx, authID, data)
}

func (r *pharmacyRepository) UpdateAvatarKey(ctx context.Context, authID uint64, avatarKey string) (*models.Pharmacy, *ce.Error) {
	return r.database.UpdateAvatarKey(ctx, authID, avatarKey)
}

func (r *pharmacyRepository) UpdateBannerKey(ctx context.Context, authID uint64, bannerKey string) (*models.Pharmacy, *ce.Error) {
	return r.database.UpdateBannerKey(ctx, authID, bannerKey)
}

func (r *pharmacyRepository) SetVerified(ctx context.Context, pharmacyID uuid.UUID, data *models.SetPharmacyVerified) *ce.Error {
	return r.database.SetVerified(ctx, pharmacyID, data)
}
