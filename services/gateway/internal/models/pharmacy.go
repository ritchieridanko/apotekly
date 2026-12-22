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
		AvatarURL     *string
		BannerURL     *string
		VerifiedAt    *time.Time
		CreatedAt     *time.Time
	}

	PharmacySummary struct {
		ID          uuid.UUID
		Name        string
		Slug        string
		OnlineHours *json.RawMessage
		DistanceM   *float64
		AvatarURL   *string
		CreatedAt   *time.Time
	}
)
