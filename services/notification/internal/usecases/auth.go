package usecases

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/notification/internal/channels"
	"github.com/ritchieridanko/apotekly/services/notification/internal/models"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"go.opentelemetry.io/otel/trace"
)

type AuthUsecase interface {
	ProcessEventAC(ctx context.Context, data *models.EventAC) (err *ce.Error)
	ProcessEventAECR(ctx context.Context, topic string, data *models.EventAECR) (err *ce.Error)
	ProcessEventAEVR(ctx context.Context, data *models.EventAEVR) (err *ce.Error)
	ProcessEventAPRR(ctx context.Context, data *models.EventAPRR) (err *ce.Error)
}

type authUsecase struct {
	ec     channels.EmailChannel
	tracer trace.Tracer
}

func NewAuthUsecase(ec channels.EmailChannel, t trace.Tracer) AuthUsecase {
	return &authUsecase{ec: ec, tracer: t}
}

func (u *authUsecase) ProcessEventAC(ctx context.Context, data *models.EventAC) *ce.Error {
	ctx, span := u.tracer.Start(ctx, "ProcessEventAC", constants.TraceAttrUsecase)
	defer span.End()

	var token string
	if data.VerificationToken != nil {
		token = *data.VerificationToken
	}

	return u.ec.SendWelcome(
		ctx,
		&models.WelcomeEmail{
			Recipient:         data.Email,
			IsEmailVerified:   data.EmailVerifiedAt != nil,
			VerificationToken: token,
		},
	)
}

func (u *authUsecase) ProcessEventAECR(ctx context.Context, topic string, data *models.EventAECR) *ce.Error {
	ctx, span := u.tracer.Start(ctx, "ProcessEventAECR", constants.TraceAttrUsecase)
	defer span.End()

	return u.ec.SendEmailChange(
		ctx,
		&models.EmailChangeEmail{
			EventID:    data.ID,
			EventTopic: topic,

			OldEmail: data.OldEmail,
			NewEmail: data.NewEmail,
			Token:    data.Token,
		},
	)
}

func (u *authUsecase) ProcessEventAEVR(ctx context.Context, data *models.EventAEVR) *ce.Error {
	ctx, span := u.tracer.Start(ctx, "ProcessEventAEVR", constants.TraceAttrUsecase)
	defer span.End()

	return u.ec.SendEmailVerification(
		ctx,
		&models.EmailVerificationEmail{
			Recipient: data.Email,
			Token:     data.Token,
		},
	)
}

func (u *authUsecase) ProcessEventAPRR(ctx context.Context, data *models.EventAPRR) *ce.Error {
	ctx, span := u.tracer.Start(ctx, "ProcessEventAPRR", constants.TraceAttrUsecase)
	defer span.End()

	return u.ec.SendPasswordReset(
		ctx,
		&models.PasswordResetEmail{
			Recipient: data.Email,
			Token:     data.Token,
		},
	)
}
