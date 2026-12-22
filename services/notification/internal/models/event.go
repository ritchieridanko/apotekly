package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
)

type (
	Event struct {
		ID      uuid.UUID
		Topic   string
		Payload json.RawMessage
	}

	EventInbox struct {
		ID         uuid.UUID
		Topic      string
		Payload    json.RawMessage
		RetryCount int
	}

	CreateEventInbox struct {
		ID      uuid.UUID
		Topic   string
		Payload json.RawMessage
	}

	RetryEventInboxP struct {
		EventID uuid.UUID
		Topic   string
	}

	RetryEventInboxD struct {
		NextRetryAt time.Time
		Error       string
	}

	CompleteEventInbox struct {
		EventID uuid.UUID
		Topic   string
	}
)

type (
	EventAC struct {
		ID                uuid.UUID      `json:"id"`
		AuthID            uint64         `json:"auth_id"`
		Email             string         `json:"email"`
		Role              constants.Role `json:"role"`
		EmailVerifiedAt   *time.Time     `json:"email_verified_at"`
		Session           *string        `json:"session"`
		VerificationToken *string        `json:"verification_token"`
		CreatedAt         *time.Time     `json:"created_at"`
	}

	EventAECR struct {
		ID        uuid.UUID      `json:"id"`
		AuthID    uint64         `json:"auth_id"`
		OldEmail  string         `json:"old_email"`
		NewEmail  string         `json:"new_email"`
		Role      constants.Role `json:"role"`
		Token     string         `json:"token"`
		CreatedAt *time.Time     `json:"created_at"`
	}

	EventAEVR struct {
		ID        uuid.UUID      `json:"id"`
		AuthID    uint64         `json:"auth_id"`
		Email     string         `json:"email"`
		Role      constants.Role `json:"role"`
		Token     string         `json:"token"`
		CreatedAt *time.Time     `json:"created_at"`
	}

	EventAPRR struct {
		ID        uuid.UUID      `json:"id"`
		AuthID    uint64         `json:"auth_id"`
		Email     string         `json:"email"`
		Role      constants.Role `json:"role"`
		Token     string         `json:"token"`
		CreatedAt *time.Time     `json:"created_at"`
	}
)
