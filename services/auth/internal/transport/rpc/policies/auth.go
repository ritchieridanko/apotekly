package policies

import "github.com/ritchieridanko/apotekly/services/shared/libs/authorizer"

var Auth map[string]*authorizer.Authorizer = map[string]*authorizer.Authorizer{
	"/auth.v1.AuthService/SignOut":            authorizer.NewAuthorizer(authorizer.AuthRequired, false),
	"/auth.v1.AuthService/ResendVerification": authorizer.NewAuthorizer(authorizer.AuthRequired, false),
	"/auth.v1.AuthService/VerifyEmail":        authorizer.NewAuthorizer(authorizer.AuthRequired, false),
	"/auth.v1.AuthService/ChangeEmail":        authorizer.NewAuthorizer(authorizer.AuthRequired, false),
	"/auth.v1.AuthService/ConfirmEmailChange": authorizer.NewAuthorizer(authorizer.AuthRequired, false),
	"/auth.v1.AuthService/ChangePassword":     authorizer.NewAuthorizer(authorizer.AuthRequired, false),
}
