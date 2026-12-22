package models

import "github.com/google/uuid"

// Product
type (
	CreateProductReq struct {
		BrandName      string
		GenericName    string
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
		Price          string
		Currency       string
		Quantity       int
		IsActive       bool
		ManufacturedBy string
		ManufacturedIn string
		RegAuthority   string
		RegIdentifier  string
		Images         []ProductImageReq
	}

	GetProductBySlugReq struct {
		ProductSlug  string
		PharmacySlug string
	}

	UpdateProductReq struct {
		// Params
		ProductID uuid.UUID

		// Data
		BrandName      *string
		GenericName    *string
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
		Price          *string
		Currency       *string
		Quantity       *int
		ManufacturedBy *string
		ManufacturedIn *string
		RegAuthority   *string
		RegIdentifier  *string
	}

	UpdateProductLocationsReq struct {
		// Params
		PharmacyID uuid.UUID

		// Data
		Latitude  float64
		Longitude float64
	}
)

// Product Image
type (
	ProductImageReq struct {
		Name     string
		ImageURL string
		AltText  *string
	}

	CreateProductImagesReq struct {
		// Params
		ProductID uuid.UUID

		// Data
		Images []ProductImageReq
	}

	UploadProductImagesReq struct {
		// Params
		ProductID uuid.UUID

		// Data
		Images []ProductImageReq
	}

	UpdateProductImageReq struct {
		// Params
		ProductImageID uuid.UUID
		ProductID      uuid.UUID

		// Data
		Name    *string
		AltText *string
	}

	ReorderProductImageReq struct {
		// Params
		ProductImageID uuid.UUID
		ProductID      uuid.UUID

		// Data
		NewSortOrder int16
	}

	DeleteProductImageReq struct {
		ProductImageID uuid.UUID
		ProductID      uuid.UUID
	}
)
