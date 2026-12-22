package models

import "github.com/ritchieridanko/apotekly/services/shared/constants"

type (
	Auth struct {
		Email           string
		Role            constants.Role
		IsEmailVerified bool
	}
)
