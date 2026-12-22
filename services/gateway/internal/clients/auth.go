package clients

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/gateway/internal/models"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/contract/apis/v1"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/types/known/emptypb"
)

var authLogField logger.Field = logger.NewField("service", "auth")

type AuthClient interface {
	SignUp(ctx context.Context, req *models.SignUpReq) (a *models.Auth, at *models.AuthToken, err *ce.Error)
	SignIn(ctx context.Context, req *models.SignInReq) (a *models.Auth, at *models.AuthToken, err *ce.Error)
	SignOut(ctx context.Context, refreshToken string) (err *ce.Error)
	IsEmailAvailable(ctx context.Context, email string) (available bool, err *ce.Error)
	RotateAuthToken(ctx context.Context, refreshToken string) (at *models.AuthToken, err *ce.Error)
	ResendVerification(ctx context.Context) (recipient string, err *ce.Error)
	VerifyEmail(ctx context.Context, req *models.VerifyEmailReq) (a *models.Auth, at *models.AuthToken, err *ce.Error)
	ChangeEmail(ctx context.Context, req *models.ChangeEmailReq) (recipient string, err *ce.Error)
	ConfirmEmailChange(ctx context.Context, emailChangeToken string) (err *ce.Error)
	ChangePassword(ctx context.Context, req *models.ChangePasswordReq) (err *ce.Error)
	ResetPassword(ctx context.Context, email string) (recipient string, err *ce.Error)
	ConfirmPasswordReset(ctx context.Context, req *models.ConfirmPasswordResetReq) (err *ce.Error)
	IsPasswordResetTokenValid(ctx context.Context, token string) (valid bool, err *ce.Error)
}

type authClient struct {
	client apis.AuthServiceClient
	tracer trace.Tracer
}

func NewAuthClient(c apis.AuthServiceClient, t trace.Tracer) AuthClient {
	return &authClient{client: c, tracer: t}
}

func (c *authClient) SignUp(ctx context.Context, req *models.SignUpReq) (*models.Auth, *models.AuthToken, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "SignUp", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.SignUp(
		ctx,
		&apis.SignUpRequest{
			Email:    req.Email,
			Password: req.Password,
		},
	)
	if err != nil {
		return nil, nil, ce.ToError(err).Append(authLogField)
	}
	return c.toAuth(resp.GetAuth()), c.toAuthToken(resp.GetAuthToken()), nil
}

func (c *authClient) SignIn(ctx context.Context, req *models.SignInReq) (*models.Auth, *models.AuthToken, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "SignIn", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.SignIn(
		ctx,
		&apis.SignInRequest{
			Email:    req.Email,
			Password: req.Password,
		},
	)
	if err != nil {
		return nil, nil, ce.ToError(err).Append(authLogField)
	}
	return c.toAuth(resp.GetAuth()), c.toAuthToken(resp.GetAuthToken()), nil
}

func (c *authClient) SignOut(ctx context.Context, refreshToken string) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "SignOut", constants.TraceAttrClient)
	defer span.End()

	_, err := c.client.SignOut(
		ctx,
		&apis.SignOutRequest{
			RefreshToken: refreshToken,
		},
	)
	if err != nil {
		return ce.ToError(err).Append(authLogField)
	}
	return nil
}

func (c *authClient) IsEmailAvailable(ctx context.Context, email string) (bool, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "CheckIsEmailAvailable", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.IsEmailAvailable(
		ctx,
		&apis.IsEmailAvailableRequest{
			Email: email,
		},
	)
	if err != nil {
		return false, ce.ToError(err).Append(authLogField)
	}
	return resp.GetIsAvailable(), nil
}

func (c *authClient) RotateAuthToken(ctx context.Context, refreshToken string) (*models.AuthToken, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "RotateAuthToken", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.RotateAuthToken(
		ctx,
		&apis.RotateAuthTokenRequest{
			RefreshToken: refreshToken,
		},
	)
	if err != nil {
		return nil, ce.ToError(err).Append(authLogField)
	}
	return c.toAuthToken(resp.GetAuthToken()), nil
}

func (c *authClient) ResendVerification(ctx context.Context) (string, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "ResendVerification", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.ResendVerification(ctx, &emptypb.Empty{})
	if err != nil {
		return "", ce.ToError(err).Append(authLogField)
	}
	return resp.GetRecipient(), nil
}

func (c *authClient) VerifyEmail(ctx context.Context, req *models.VerifyEmailReq) (*models.Auth, *models.AuthToken, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "VerifyEmail", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.VerifyEmail(
		ctx,
		&apis.VerifyEmailRequest{
			RefreshToken:      req.RefreshToken,
			VerificationToken: req.VerificationToken,
		},
	)
	if err != nil {
		return nil, nil, ce.ToError(err).Append(authLogField)
	}
	return c.toAuth(resp.GetAuth()), c.toAuthToken(resp.GetAuthToken()), nil
}

func (c *authClient) ChangeEmail(ctx context.Context, req *models.ChangeEmailReq) (string, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "ChangeEmail", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.ChangeEmail(
		ctx,
		&apis.ChangeEmailRequest{
			Password: req.Password,
			NewEmail: req.NewEmail,
		},
	)
	if err != nil {
		return "", ce.ToError(err).Append(authLogField)
	}
	return resp.GetRecipient(), nil
}

func (c *authClient) ConfirmEmailChange(ctx context.Context, emailChangeToken string) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "ConfirmEmailChange", constants.TraceAttrClient)
	defer span.End()

	_, err := c.client.ConfirmEmailChange(
		ctx,
		&apis.ConfirmEmailChangeRequest{
			EmailChangeToken: emailChangeToken,
		},
	)
	if err != nil {
		return ce.ToError(err).Append(authLogField)
	}
	return nil
}

func (c *authClient) ChangePassword(ctx context.Context, req *models.ChangePasswordReq) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "ChangePassword", constants.TraceAttrClient)
	defer span.End()

	_, err := c.client.ChangePassword(
		ctx,
		&apis.ChangePasswordRequest{
			OldPassword: req.OldPassword,
			NewPassword: req.NewPassword,
		},
	)
	if err != nil {
		return ce.ToError(err).Append(authLogField)
	}
	return nil
}

func (c *authClient) ResetPassword(ctx context.Context, email string) (string, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "ResetPassword", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.ResetPassword(
		ctx,
		&apis.ResetPasswordRequest{
			Email: email,
		},
	)
	if err != nil {
		return "", ce.ToError(err).Append(authLogField)
	}
	return resp.GetRecipient(), nil
}

func (c *authClient) ConfirmPasswordReset(ctx context.Context, req *models.ConfirmPasswordResetReq) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "ConfirmPasswordReset", constants.TraceAttrClient)
	defer span.End()

	_, err := c.client.ConfirmPasswordReset(
		ctx,
		&apis.ConfirmPasswordResetRequest{
			PasswordResetToken: req.PasswordResetToken,
			NewPassword:        req.NewPassword,
		},
	)
	if err != nil {
		return ce.ToError(err).Append(authLogField)
	}
	return nil
}

func (c *authClient) IsPasswordResetTokenValid(ctx context.Context, token string) (bool, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "CheckIsPasswordResetTokenValid", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.IsPasswordResetTokenValid(
		ctx,
		&apis.IsPasswordResetTokenValidRequest{
			Token: token,
		},
	)
	if err != nil {
		return false, ce.ToError(err).Append(authLogField)
	}
	return resp.GetIsValid(), nil
}

func (c *authClient) toAuth(a *apis.Auth) *models.Auth {
	if a == nil {
		return nil
	}
	return &models.Auth{
		Email:           a.GetEmail(),
		Role:            constants.Role(a.GetRole()),
		IsEmailVerified: a.GetIsEmailVerified(),
	}
}

func (c *authClient) toAuthToken(at *apis.AuthToken) *models.AuthToken {
	if at == nil {
		return nil
	}
	return &models.AuthToken{
		AccessToken:  c.toAccessToken(at.GetAccessToken()),
		RefreshToken: c.toRefreshToken(at.GetRefreshToken()),
	}
}

func (c *authClient) toAccessToken(at *apis.AccessToken) *models.AccessToken {
	if at == nil {
		return nil
	}
	return &models.AccessToken{
		Token:      at.GetToken(),
		ExpiresInS: at.GetExpiresInS(),
	}
}

func (c *authClient) toRefreshToken(rt *apis.RefreshToken) *models.RefreshToken {
	if rt == nil {
		return nil
	}
	return &models.RefreshToken{
		Token:      rt.GetToken(),
		ExpiresInS: rt.GetExpiresInS(),
	}
}
