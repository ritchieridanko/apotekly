package authorizer

import "github.com/ritchieridanko/apotekly/services/shared/constants"

type authMode string

const (
	AuthOptional authMode = "optional"
	AuthRequired authMode = "required"
)

type Authorizer struct {
	authentication    authMode
	emailVerification bool
	roles             map[constants.Role]struct{}
}

func NewAuthorizer(am authMode, emailVerification bool, rs ...constants.Role) *Authorizer {
	roles := make(map[constants.Role]struct{}, len(rs))
	for _, r := range rs {
		roles[r] = struct{}{}
	}
	return &Authorizer{
		authentication:    am,
		emailVerification: emailVerification,
		roles:             roles,
	}
}

func (a *Authorizer) IsAuthOptional() bool {
	return a.authentication == AuthOptional
}

func (a *Authorizer) IsAuthRequired() bool {
	return a.authentication == AuthRequired
}

func (a *Authorizer) IsEmailVerificationRequired() bool {
	return a.emailVerification
}

func (a *Authorizer) IsRoleRequired() bool {
	return len(a.roles) > 0
}

func (a *Authorizer) IsRoleAuthorized(r constants.Role) bool {
	_, authorized := a.roles[r]
	return authorized
}
