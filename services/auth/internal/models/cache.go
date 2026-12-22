package models

import "time"

type (
	SetEmailChangeToken struct {
		AuthID   uint64
		NewEmail string
		Token    string
		Duration time.Duration
	}

	SetEmailVerificationToken struct {
		AuthID   uint64
		Token    string
		Duration time.Duration
	}

	SetOAuthState struct {
		State    string
		Provider string
		Duration time.Duration
	}

	SetPasswordResetToken struct {
		AuthID   uint64
		Token    string
		Duration time.Duration
	}
)
