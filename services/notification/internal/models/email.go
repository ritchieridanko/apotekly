package models

import "github.com/google/uuid"

type (
	EmailChangeEmail struct {
		// Event Information
		EventID    uuid.UUID
		EventTopic string

		// Data
		OldEmail string
		NewEmail string
		Token    string
	}

	EmailVerificationEmail struct {
		Recipient string
		Token     string
	}

	PasswordResetEmail struct {
		Recipient string
		Token     string
	}

	WelcomeEmail struct {
		Recipient         string
		IsEmailVerified   bool
		VerificationToken string
	}
)
