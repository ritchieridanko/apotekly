package models

import (
	"time"

	"github.com/google/uuid"
)

type (
	User struct {
		ID        uuid.UUID
		Name      string
		Sex       *string
		Birthdate *time.Time
		Phone     *string
		AvatarURL *string
		CreatedAt *time.Time
	}

	Address struct {
		ID           uint64
		Label        string
		Recipient    string
		Phone        string
		Notes        *string
		IsPrimary    bool
		Country      string
		Subdivision1 *string
		Subdivision2 *string
		Subdivision3 *string
		Subdivision4 *string
		Street       string
		PostalCode   string
		Latitude     float64
		Longitude    float64
	}
)
