package models

import (
	"time"

	"github.com/google/uuid"
)

type (
	Product struct {
		ID             uuid.UUID
		PharmacyID     uuid.UUID
		BrandName      string
		GenericName    string
		Slug           string
		Description    *string
		RequiresRX     bool
		DosageForm     string
		Strength       *string
		PackUnit       string
		PackSize       int
		HeightCM       float64
		LengthCM       float64
		WidthCM        float64
		WeightG        float64
		Price          int64
		Currency       string
		Quantity       int
		IsActive       bool
		ManufacturedBy string
		ManufacturedIn string
		RegAuthority   string
		RegIdentifier  string
		Images         []ProductImage
		CreatedAt      time.Time
	}

	CreateProduct struct {
		PharmacyID     uuid.UUID
		BrandName      string
		GenericName    string
		Slug           string
		Description    *string
		RequiresRX     bool
		DosageForm     string
		Strength       *string
		PackUnit       string
		PackSize       int
		HeightCM       float64
		LengthCM       float64
		WidthCM        float64
		WeightG        float64
		Price          int64
		Currency       string
		Quantity       int
		IsActive       bool
		Location       string
		ManufacturedBy string
		ManufacturedIn string
		RegAuthority   string
		RegIdentifier  string
	}

	GetProductBySlug struct {
		Slug       string
		PharmacyID uuid.UUID
	}

	UpdateProductP struct {
		ProductID  uuid.UUID
		PharmacyID uuid.UUID
	}

	UpdateProductD struct {
		BrandName      *string
		GenericName    *string
		Slug           *string
		Description    *string
		RequiresRX     *bool
		DosageForm     *string
		Strength       *string
		PackUnit       *string
		PackSize       *int
		HeightCM       *float64
		LengthCM       *float64
		WidthCM        *float64
		WeightG        *float64
		Price          *int64
		Currency       *string
		Quantity       *int
		ManufacturedBy *string
		ManufacturedIn *string
		RegAuthority   *string
		RegIdentifier  *string
	}

	UpdateProductLocations struct {
		Latitude  float64
		Longitude float64
	}

	DeleteProduct struct {
		ProductID  uuid.UUID
		PharmacyID uuid.UUID
	}
)
