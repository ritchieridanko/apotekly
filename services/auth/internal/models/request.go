package models

import "github.com/ritchieridanko/apotekly/services/shared/constants"

// Auth
type (
	ChangeEmailReq struct {
		Password string
		NewEmail string
	}

	ChangePasswordReq struct {
		OldPassword string
		NewPassword string
	}

	ConfirmPasswordResetReq struct {
		PasswordResetToken string
		NewPassword        string
	}

	SignInReq struct {
		Email    string
		Password string
	}

	SignUpReq struct {
		Email    string
		Password string
	}

	VerifyEmailReq struct {
		RefreshToken      string
		VerificationToken string
	}
)

// OAuth
type (
	OAuthCallbackReq struct {
		Code     string
		State    string
		Provider string
	}
)

// Session
type (
	CreateSessionReq struct {
		AuthID          uint64
		Role            constants.Role
		IsEmailVerified bool
	}

	RefreshSessionReq struct {
		AuthID          uint64
		Role            constants.Role
		IsEmailVerified bool
		RefreshToken    string
	}
)
