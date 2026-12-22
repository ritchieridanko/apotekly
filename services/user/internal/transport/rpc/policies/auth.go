package policies

import "github.com/ritchieridanko/apotekly/services/shared/libs/authorizer"

var Auth map[string]*authorizer.Authorizer = map[string]*authorizer.Authorizer{
	// User
	"/user.v1.UserService/CreateUser":       authorizer.NewAuthorizer(authorizer.AuthRequired, false),
	"/user.v1.UserService/GetMe":            authorizer.NewAuthorizer(authorizer.AuthRequired, false),
	"/user.v1.UserService/UpdateUser":       authorizer.NewAuthorizer(authorizer.AuthRequired, false),
	"/user.v1.UserService/UpdateUserAvatar": authorizer.NewAuthorizer(authorizer.AuthRequired, false),

	// Address
	"/user.v1.AddressService/CreateAddress":     authorizer.NewAuthorizer(authorizer.AuthRequired, false),
	"/user.v1.AddressService/GetAllAddresses":   authorizer.NewAuthorizer(authorizer.AuthRequired, false),
	"/user.v1.AddressService/UpdateAddress":     authorizer.NewAuthorizer(authorizer.AuthRequired, false),
	"/user.v1.AddressService/SetPrimaryAddress": authorizer.NewAuthorizer(authorizer.AuthRequired, false),
	"/user.v1.AddressService/DeleteAddress":     authorizer.NewAuthorizer(authorizer.AuthRequired, false),
}
