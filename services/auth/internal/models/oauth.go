package models

type (
	CreateOAuth struct {
		AuthID   uint64
		Provider string
		Subject  string
	}
)
