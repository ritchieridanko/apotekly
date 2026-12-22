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
		AvatarKey *string
		AvatarURL *string
		CreatedAt time.Time
	}

	CreateUser struct {
		AuthID    uint64
		Name      string
		Sex       *string
		Birthdate *time.Time
		Phone     *string
	}

	UpdateUser struct {
		Name      *string
		Sex       *string
		Birthdate *time.Time
		Phone     *string
	}
)
