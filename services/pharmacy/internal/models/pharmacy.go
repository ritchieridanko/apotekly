package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type (
	Pharmacy struct {
		ID            uuid.UUID
		Name          string
		LegalName     *string
		Slug          string
		Description   *string
		Status        string
		IsOperational bool
		OnlineHours   *json.RawMessage
		Country       string
		Subdivision1  *string
		Subdivision2  *string
		Subdivision3  *string
		Subdivision4  *string
		Street        string
		PostalCode    string
		Latitude      float64
		Longitude     float64
		Email         *string
		Phone         *string
		Website       *string
		Whatsapp      *string
		AvatarKey     *string
		AvatarURL     *string
		BannerKey     *string
		BannerURL     *string
		VerifiedAt    *time.Time
		CreatedAt     time.Time
	}

	PharmacySummary struct {
		ID          uuid.UUID
		Name        string
		Slug        string
		OnlineHours *json.RawMessage
		DistanceM   *float64
		AvatarKey   *string
		AvatarURL   *string
		CreatedAt   time.Time
	}

	CreatePharmacy struct {
		AuthID       uint64
		Name         string
		LegalName    *string
		Slug         string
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

	GetAllPharmacies struct {
		// Queries
		Latitude  *float64
		Longitude *float64
		Location  *string

		// Pagination
		*PharmacyCursor
		Limit int
	}

	UpdatePharmacy struct {
		Name         *string
		LegalName    *string
		Slug         *string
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

	SetPharmacyVerified struct {
		VerifiedBy uuid.UUID
		Status     string
	}
)

func (p *GetAllPharmacies) HasLocation() bool {
	return p.WithCoordinates() || p.WithLocationPoint()
}

func (p *GetAllPharmacies) WithCoordinates() bool {
	return p.Latitude != nil && p.Longitude != nil
}

func (p *GetAllPharmacies) WithLocationPoint() bool {
	return p.Location != nil
}
