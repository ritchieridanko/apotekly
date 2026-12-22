package jwt

import (
	"github.com/golang-jwt/jwt/v5"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
)

type (
	Identity struct {
		AuthID          uint64
		Role            constants.Role
		IsEmailVerified bool
		PharmacyID      *string
	}

	Claim struct {
		AuthID          uint64
		Role            constants.Role
		IsEmailVerified bool
		PharmacyID      *string
		jwt.RegisteredClaims
	}
)
