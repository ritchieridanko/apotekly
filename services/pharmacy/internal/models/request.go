package models

import (
	"encoding/json"

	"github.com/google/uuid"
)

// Pharmacy
type (
	CreatePharmacyReq struct {
		Name         string
		LegalName    *string
		Description  *string
		OnlineHours  *json.RawMessage
		Country      string
		Subdivision1 *string
		Subdivision2 *string
		Subdivision3 *string
		Subdivision4 *string
		Street       string
		PostalCode   string
		Latitude     float64
		Longitude    float64
		Email        *string
		Phone        *string
		Website      *string
		Whatsapp     *string
	}

	GetAllPharmaciesReq struct {
		// Queries
		Latitude  *float64
		Longitude *float64

		// Pagination
		Cursor *string
		Limit  int
	}

	UpdatePharmacyReq struct {
		Name         *string
		LegalName    *string
		Description  *string
		OnlineHours  *json.RawMessage
		Country      *string
		Subdivision1 *string
		Subdivision2 *string
		Subdivision3 *string
		Subdivision4 *string
		Street       *string
		PostalCode   *string
		Latitude     *float64
		Longitude    *float64
		Email        *string
		Phone        *string
		Website      *string
		Whatsapp     *string
	}
)

// Product
type (
	UpdateProductLocationsReq struct {
		// Params
		PharmacyID uuid.UUID

		// Data
		Latitude  float64
		Longitude float64
	}
)
