package models

import (
	"time"

	"github.com/google/uuid"
)

type PharmacyCursor struct {
	AfterDistanceM *float64   `json:"after_distance_m"`
	AfterCreatedAt *time.Time `json:"after_created_at"`
	AfterID        *uuid.UUID `json:"after_id"`
}
