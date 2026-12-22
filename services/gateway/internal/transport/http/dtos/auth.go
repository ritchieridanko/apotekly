package dtos

// Requests
type (
	ChangeEmailRequest struct {
		Password string `json:"password" binding:"required"`
		NewEmail string `json:"new_email" binding:"required"`
	}

	ChangePasswordRequest struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}

	ConfirmEmailChangeRequest struct {
		EmailChangeToken string `form:"token" binding:"required"`
	}

	ConfirmPasswordResetRequest struct {
		PasswordResetToken string `json:"token" binding:"required"`
		NewPassword        string `json:"new_password" binding:"required"`
	}

	IsEmailAvailableRequest struct {
		Email string `form:"email" binding:"required"`
	}

	IsPasswordResetTokenValidRequest struct {
		Token string `form:"token" binding:"required"`
	}

	ResetPasswordRequest struct {
		Email string `json:"email" binding:"required"`
	}

	RotateAuthTokenRequest struct {
		RememberMe bool `json:"remember_me"`
	}

	SignInRequest struct {
		Email      string `json:"email" binding:"required"`
		Password   string `json:"password" binding:"required"`
		RememberMe bool   `json:"remember_me"`
	}

	SignUpRequest struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	VerifyEmailRequest struct {
		VerificationToken string `form:"token" binding:"required"`
		RememberMe        bool   `json:"remember_me"`
	}

	// OAuth
	OAuthCallbackRequest struct {
		Code      string `form:"code"`
		State     string `form:"state"`
		Error     string `form:"error"`
		ErrorDesc string `form:"error_description"`
	}
)

// Responses
type (
	AccessToken struct {
		Token      string `json:"token"`
		ExpiresInS uint64 `json:"expires_in_s"`
	}

	Auth struct {
		Email           string `json:"email"`
		Role            string `json:"role"`
		IsEmailVerified bool   `json:"is_email_verified"`
	}

	ChangeEmailResponse struct {
		Recipient string `json:"recipient"`
	}

	IsEmailAvailableResponse struct {
		IsAvailable bool `json:"is_available"`
	}

	IsPasswordResetTokenValidResponse struct {
		IsValid bool `json:"is_valid"`
	}

	ResendVerificationResponse struct {
		Recipient string `json:"recipient"`
	}

	ResetPasswordResponse struct {
		Recipient string `json:"recipient"`
	}

	RotateAuthTokenResponse struct {
		AccessToken *AccessToken `json:"access_token,omitempty"`
	}

	SignInResponse struct {
		Auth        *Auth        `json:"auth,omitempty"`
		AccessToken *AccessToken `json:"access_token,omitempty"`
	}

	SignUpResponse struct {
		Auth        *Auth        `json:"auth,omitempty"`
		AccessToken *AccessToken `json:"access_token,omitempty"`
	}

	VerifyEmailResponse struct {
		Auth        *Auth        `json:"auth,omitempty"`
		AccessToken *AccessToken `json:"access_token,omitempty"`
	}
)
