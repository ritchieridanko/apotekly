package models

import (
	"time"

	"github.com/google/uuid"
)

type (
	SetPharmacyIDBySlug struct {
		Slug       string
		PharmacyID uuid.UUID
		Duration   time.Duration
	}
)
