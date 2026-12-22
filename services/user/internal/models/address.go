package models

import "github.com/ritchieridanko/apotekly/services/shared/libs/utils"

type (
	Address struct {
		ID           uint64
		Label        string
		Recipient    string
		Phone        string
		Notes        *string
		IsPrimary    bool
		Country      string
		Subdivision1 *string
		Subdivision2 *string
		Subdivision3 *string
		Subdivision4 *string
		Street       string
		PostalCode   string
		Latitude     float64
		Longitude    float64
	}

	CreateAddress struct {
		AuthID       uint64
		Label        string
		Recipient    string
		Phone        string
		Notes        *string
		IsPrimary    bool
		Country      string
		Subdivision1 *string
		Subdivision2 *string
		Subdivision3 *string
		Subdivision4 *string
		Street       string
		PostalCode   string
		Latitude     float64
		Longitude    float64
	}

	GetAllAddresses struct {
		AuthID uint64
		utils.OffsetPagination
	}

	UpdateAddressP struct {
		AddressID uint64
		AuthID    uint64
	}

	UpdateAddressD struct {
		Label        *string
		Recipient    *string
		Phone        *string
		Notes        *string
		Country      *string
		Subdivision1 *string
		Subdivision2 *string
		Subdivision3 *string
		Subdivision4 *string
		Street       *string
		PostalCode   *string
		Latitude     *float64
		Longitude    *float64
	}

	DeleteAddress struct {
		AddressID uint64
		AuthID    uint64
	}

	SetPrimaryAddress struct {
		AddressID uint64
		AuthID    uint64
	}
)
