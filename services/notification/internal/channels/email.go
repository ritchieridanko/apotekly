package channels

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"time"

	"github.com/ritchieridanko/apotekly/services/notification/internal/models"
	"github.com/ritchieridanko/apotekly/services/notification/internal/templates"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/infra/mailer"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"go.opentelemetry.io/otel/trace"
	"gopkg.in/gomail.v2"
)

type EmailChannel interface {
	SendEmailChange(ctx context.Context, data *models.EmailChangeEmail) (err *ce.Error)
	SendEmailVerification(ctx context.Context, data *models.EmailVerificationEmail) (err *ce.Error)
	SendPasswordReset(ctx context.Context, data *models.PasswordResetEmail) (err *ce.Error)
	SendWelcome(ctx context.Context, data *models.WelcomeEmail) (err *ce.Error)
}

type emailChannel struct {
	clientAddr string
	sender     string
	logoURL    string
	mailer     *mailer.Mailer
	template   *template.Template
	logger     *logger.Logger
	tracer     trace.Tracer
}

func NewEmailChannel(
	clientAddr,
	sender,
	logoURL string,
	m *mailer.Mailer,
	l *logger.Logger,
	t trace.Tracer,
) (EmailChannel, error) {
	tmpl, err := template.ParseFS(templates.Email, "emails/*.html.tmpl", "emails/partials/*.html.tmpl")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize email channel: %w", err)
	}
	return &emailChannel{
		clientAddr: clientAddr,
		sender:     sender,
		logoURL:    logoURL,
		mailer:     m,
		template:   tmpl,
		logger:     l,
		tracer:     t,
	}, nil
}

func (c *emailChannel) SendEmailChange(ctx context.Context, data *models.EmailChangeEmail) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "SendEmailChange", constants.TraceAttrChannelEmail)
	defer span.End()

	// Tokenized URL Generation
	url, err := utils.GenerateTokenizedURL(
		c.clientAddr,
		"/auth/change-email",
		data.Token,
	)
	if err != nil {
		return ce.NewError(ce.CodeURLGenerationFailed, ce.MsgInternalServer, err)
	}

	// NEW EMAIL CONFIRMATION
	// Template Building
	body, buildErr := c.buildTemplate(
		"email_change_new",
		map[string]any{
			"Subject":   "Confirm Email Change!",
			"Recipient": data.NewEmail,
			"URL":       url,
			"Title":     "Email Change",
			"LogoURL":   c.logoURL,
			"Year":      time.Now().UTC().Year(),
		},
	)
	if buildErr != nil {
		return buildErr
	}

	// Message Composition
	msg := c.composeMessage([]string{data.NewEmail}, "Confirm Email Change!", body.String())

	// Email Delivery
	if err := c.send(msg); err != nil {
		return err
	}

	// OLD EMAIL NOTIFICATION
	// Template Building
	body, buildErr = c.buildTemplate(
		"email_change_old",
		map[string]any{
			"Subject":   "Email Change Requested!",
			"Recipient": data.OldEmail,
			"NewEmail":  data.NewEmail,
			"Title":     "Email Change Notification",
			"LogoURL":   c.logoURL,
			"Year":      time.Now().UTC().Year(),
		},
	)
	if buildErr != nil {
		return buildErr
	}

	// Message Composition
	msg = c.composeMessage([]string{data.OldEmail}, "Email Change Requested!", body.String())

	// Email Delivery
	if err := c.send(msg); err != nil {
		c.logger.Warn(
			ctx,
			"sent new email confirmation. failed to send old email notification",
			logger.NewField("event_id", data.EventID.String()),
			logger.NewField("event_topic", data.EventTopic),
			logger.NewField("error_code", err.Code()),
			logger.NewField("error", err.Unwrap()),
		)
	}
	return nil
}

func (c *emailChannel) SendEmailVerification(ctx context.Context, data *models.EmailVerificationEmail) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "SendEmailVerification", constants.TraceAttrChannelEmail)
	defer span.End()

	// Tokenized URL Generation
	url, err := utils.GenerateTokenizedURL(
		c.clientAddr,
		"/auth/verify-email",
		data.Token,
	)
	if err != nil {
		return ce.NewError(ce.CodeURLGenerationFailed, ce.MsgInternalServer, err)
	}

	// Template Building
	body, buildErr := c.buildTemplate(
		"email_verification",
		map[string]any{
			"Subject":   "Verify Your Account!",
			"Recipient": data.Recipient,
			"URL":       url,
			"Title":     "Email Verification",
			"LogoURL":   c.logoURL,
			"Year":      time.Now().UTC().Year(),
		},
	)
	if buildErr != nil {
		return buildErr
	}

	// Message Composition
	msg := c.composeMessage([]string{data.Recipient}, "Verify Your Account!", body.String())

	// Email Delivery
	return c.send(msg)
}

func (c *emailChannel) SendPasswordReset(ctx context.Context, data *models.PasswordResetEmail) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "SendPasswordReset", constants.TraceAttrChannelEmail)
	defer span.End()

	// Tokenized URL Generation
	url, err := utils.GenerateTokenizedURL(
		c.clientAddr,
		"/auth/reset-password",
		data.Token,
	)
	if err != nil {
		return ce.NewError(ce.CodeURLGenerationFailed, ce.MsgInternalServer, err)
	}

	// Template Building
	body, buildErr := c.buildTemplate(
		"password_reset",
		map[string]any{
			"Subject":   "Reset Your Password!",
			"Recipient": data.Recipient,
			"URL":       url,
			"Title":     "Password Reset",
			"LogoURL":   c.logoURL,
			"Year":      time.Now().UTC().Year(),
		},
	)
	if buildErr != nil {
		return buildErr
	}

	// Message Composition
	msg := c.composeMessage([]string{data.Recipient}, "Reset Your Password!", body.String())

	// Email Delivery
	return c.send(msg)
}

func (c *emailChannel) SendWelcome(ctx context.Context, data *models.WelcomeEmail) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "SendWelcome", constants.TraceAttrChannelEmail)
	defer span.End()

	// Tokenized URL Generation
	var url string
	if data.IsEmailVerified {
		url = c.clientAddr
	} else {
		tokenizedURL, err := utils.GenerateTokenizedURL(
			c.clientAddr,
			"/auth/verify-email",
			data.VerificationToken,
		)
		if err != nil {
			return ce.NewError(ce.CodeURLGenerationFailed, ce.MsgInternalServer, err)
		}

		url = tokenizedURL
	}

	// Template Building
	body, err := c.buildTemplate(
		"welcome",
		map[string]any{
			"Subject":         "Welcome Aboard!",
			"Recipient":       data.Recipient,
			"URL":             url,
			"IsEmailVerified": data.IsEmailVerified,
			"Title":           "Welcome to Apotekly",
			"LogoURL":         c.logoURL,
			"Year":            time.Now().UTC().Year(),
		},
	)
	if err != nil {
		return err
	}

	// Message Composition
	msg := c.composeMessage([]string{data.Recipient}, "Welcome Aboard!", body.String())

	// Email Delivery
	return c.send(msg)
}

func (c *emailChannel) buildTemplate(template string, data map[string]any) (bytes.Buffer, *ce.Error) {
	var buf bytes.Buffer
	if err := c.template.ExecuteTemplate(&buf, template, data); err != nil {
		return bytes.Buffer{}, ce.NewError(
			ce.CodeEmailTemplatingFailed,
			ce.MsgInternalServer,
			err,
			logger.NewField("email_template", template),
		)
	}
	return buf, nil
}

func (c *emailChannel) composeMessage(recipients []string, subject, body string) *gomail.Message {
	msg := gomail.NewMessage()
	msg.SetHeader("From", c.sender)
	msg.SetHeader("To", recipients...)
	msg.SetHeader("Subject", utils.ToMIMEBase64(subject))
	msg.SetBody("text/plain", "Please view this email in an HTML-compatible client!")
	msg.AddAlternative("text/html", body)
	return msg
}

func (c *emailChannel) send(msg *gomail.Message) *ce.Error {
	if err := c.mailer.Send(msg); err != nil {
		return ce.NewError(ce.CodeEmailDeliveryFailed, ce.MsgInternalServer, err)
	}
	return nil
}
