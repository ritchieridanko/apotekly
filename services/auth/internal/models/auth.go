package models

import (
	"time"

	"github.com/ritchieridanko/apotekly/services/shared/constants"
)

type (
	Auth struct {
		ID              uint64
		Email           string
		Password        *string
		Role            constants.Role
		EmailVerifiedAt *time.Time
	}

	CreateAuth struct {
		Email           string
		Password        *string
		Role            constants.Role
		EmailVerifiedAt *time.Time
	}
)

func (a *Auth) IsEmailVerified() bool {
	return a.EmailVerifiedAt != nil
}
