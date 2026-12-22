package dtos

import (
	"encoding/json"
	"time"
)

// Requests
type (
	CreatePharmacyRequest struct {
		// Data
		Name         string           `json:"name" binding:"required"`
		LegalName    *string          `json:"legal_name"`
		Description  *string          `json:"description"`
		OnlineHours  *json.RawMessage `json:"online_hours"`
		Country      string           `json:"country" binding:"required"`
		Subdivision1 *string          `json:"subdivision_1"`
		Subdivision2 *string          `json:"subdivision_2"`
		Subdivision3 *string          `json:"subdivision_3"`
		Subdivision4 *string          `json:"subdivision_4"`
		Street       string           `json:"street" binding:"required"`
		PostalCode   string           `json:"postal_code" binding:"required"`
		Latitude     float64          `json:"latitude" binding:"required"`
		Longitude    float64          `json:"longitude" binding:"required"`
		Email        *string          `json:"email"`
		Phone        *string          `json:"phone"`
		Website      *string          `json:"website"`
		Whatsapp     *string          `json:"whatsapp"`

		// Auth Info
		RememberMe bool `json:"remember_me"`
	}

	GetAllPharmaciesRequest struct {
		// Queries
		Latitude  *float64 `form:"latitude"`
		Longitude *float64 `form:"longitude"`

		// Pagination
		CursorPaginationParams
	}

	UpdatePharmacyRequest struct {
		Name         *string          `json:"name"`
		LegalName    *string          `json:"legal_name"`
		Description  *string          `json:"description"`
		OnlineHours  *json.RawMessage `json:"online_hours"`
		Country      *string          `json:"country"`
		Subdivision1 *string          `json:"subdivision_1"`
		Subdivision2 *string          `json:"subdivision_2"`
		Subdivision3 *string          `json:"subdivision_3"`
		Subdivision4 *string          `json:"subdivision_4"`
		Street       *string          `json:"street"`
		PostalCode   *string          `json:"postal_code"`
		Latitude     *float64         `json:"latitude"`
		Longitude    *float64         `json:"longitude"`
		Email        *string          `json:"email"`
		Phone        *string          `json:"phone"`
		Website      *string          `json:"website"`
		Whatsapp     *string          `json:"whatsapp"`
	}

	UpdatePharmacyAvatarRequest struct {
		AvatarURL string `json:"avatar_url" binding:"required"`
	}

	UpdatePharmacyBannerRequest struct {
		BannerURL string `json:"banner_url" binding:"required"`
	}
)

// Responses
type (
	Pharmacy struct {
		ID            string           `json:"id"`
		Name          string           `json:"name"`
		LegalName     *string          `json:"legal_name"`
		Slug          string           `json:"slug"`
		Description   *string          `json:"description"`
		Status        string           `json:"status"`
		IsOperational bool             `json:"is_operational"`
		OnlineHours   *json.RawMessage `json:"online_hours"`
		Country       string           `json:"country"`
		Subdivision1  *string          `json:"subdivision_1"`
		Subdivision2  *string          `json:"subdivision_2"`
		Subdivision3  *string          `json:"subdivision_3"`
		Subdivision4  *string          `json:"subdivision_4"`
		Street        string           `json:"street"`
		PostalCode    string           `json:"postal_code"`
		Latitude      float64          `json:"latitude"`
		Longitude     float64          `json:"longitude"`
		Email         *string          `json:"email"`
		Phone         *string          `json:"phone"`
		Website       *string          `json:"website"`
		Whatsapp      *string          `json:"whatsapp"`
		AvatarURL     *string          `json:"avatar_url"`
		BannerURL     *string          `json:"banner_url"`
		VerifiedAt    *time.Time       `json:"verified_at"`
		CreatedAt     *time.Time       `json:"created_at"`
	}

	PharmacySummary struct {
		ID          string           `json:"id"`
		Name        string           `json:"name"`
		Slug        string           `json:"slug"`
		OnlineHours *json.RawMessage `json:"online_hours"`
		DistanceM   *float64         `json:"distance_m"`
		AvatarURL   *string          `json:"avatar_url"`
		CreatedAt   *time.Time       `json:"created_at"`
	}

	CreatePharmacyResponse struct {
		Pharmacy    *Pharmacy    `json:"pharmacy,omitempty"`
		AccessToken *AccessToken `json:"access_token,omitempty"`
	}

	PharmacyGetMeResponse struct {
		Pharmacy *Pharmacy `json:"pharmacy,omitempty"`
	}

	GetPharmacyBySlugResponse struct {
		Pharmacy *Pharmacy `json:"pharmacy,omitempty"`
	}

	GetAllPharmaciesResponse struct {
		Pharmacies []PharmacySummary `json:"pharmacies"`
	}

	UpdatePharmacyResponse struct {
		Pharmacy *Pharmacy `json:"pharmacy,omitempty"`
	}

	UpdatePharmacyAvatarResponse struct {
		Pharmacy *Pharmacy `json:"pharmacy,omitempty"`
	}

	UpdatePharmacyBannerResponse struct {
		Pharmacy *Pharmacy `json:"pharmacy,omitempty"`
	}
)
