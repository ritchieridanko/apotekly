package policies

import (
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/libs/authorizer"
)

var Auth map[string]*authorizer.Authorizer = map[string]*authorizer.Authorizer{
	// Pharmacy
	"/pharmacy.v1.PharmacyService/CreatePharmacy": authorizer.NewAuthorizer(
		authorizer.AuthRequired,
		true,
		constants.RoleUser,
	),
	"/pharmacy.v1.PharmacyService/GetMe": authorizer.NewAuthorizer(
		authorizer.AuthRequired,
		true,
		constants.RolePharmacy,
	),
	"/pharmacy.v1.PharmacyService/GetAllPharmacies": authorizer.NewAuthorizer(
		authorizer.AuthOptional,
		false,
	),
	"/pharmacy.v1.PharmacyService/UpdatePharmacy": authorizer.NewAuthorizer(
		authorizer.AuthRequired,
		true,
		constants.RolePharmacy,
	),
	"/pharmacy.v1.PharmacyService/UpdatePharmacyAvatar": authorizer.NewAuthorizer(
		authorizer.AuthRequired,
		true,
		constants.RolePharmacy,
	),
	"/pharmacy.v1.PharmacyService/UpdatePharmacyBanner": authorizer.NewAuthorizer(
		authorizer.AuthRequired,
		true,
		constants.RolePharmacy,
	),
	"/pharmacy.v1.PharmacyService/VerifyPharmacy": authorizer.NewAuthorizer(
		authorizer.AuthRequired,
		true,
		constants.RoleAdmin,
	),
}
