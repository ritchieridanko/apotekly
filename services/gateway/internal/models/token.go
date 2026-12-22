package models

type (
	AccessToken struct {
		Token      string
		ExpiresInS uint64
	}

	RefreshToken struct {
		Token      string
		ExpiresInS uint64
	}

	AuthToken struct {
		AccessToken  *AccessToken
		RefreshToken *RefreshToken
	}
)
