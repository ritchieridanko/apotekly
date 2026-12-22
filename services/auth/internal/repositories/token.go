package repositories

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/auth/internal/models"
	"github.com/ritchieridanko/apotekly/services/auth/internal/repositories/cache"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
)

type TokenRepository interface {
	SetEmailChange(ctx context.Context, data *models.SetEmailChangeToken) (err *ce.Error)
	UseEmailChange(ctx context.Context, token string) (authID uint64, newEmail string, err *ce.Error)
	SetEmailVerification(ctx context.Context, data *models.SetEmailVerificationToken) (err *ce.Error)
	UseEmailVerification(ctx context.Context, token string) (authID uint64, err *ce.Error)
	SetPasswordReset(ctx context.Context, data *models.SetPasswordResetToken) (err *ce.Error)
	UsePasswordReset(ctx context.Context, token string) (authID uint64, err *ce.Error)
	IsPasswordResetValid(ctx context.Context, token string) (valid bool, err *ce.Error)
}

type tokenRepository struct {
	cache cache.TokenCache
}

func NewTokenRepository(cc cache.TokenCache) TokenRepository {
	return &tokenRepository{cache: cc}
}

func (r *tokenRepository) SetEmailChange(ctx context.Context, data *models.SetEmailChangeToken) *ce.Error {
	return r.cache.SetEmailChange(ctx, data)
}

func (r *tokenRepository) UseEmailChange(ctx context.Context, token string) (uint64, string, *ce.Error) {
	return r.cache.UseEmailChange(ctx, token)
}

func (r *tokenRepository) SetEmailVerification(ctx context.Context, data *models.SetEmailVerificationToken) *ce.Error {
	return r.cache.SetEmailVerification(ctx, data)
}

func (r *tokenRepository) UseEmailVerification(ctx context.Context, token string) (uint64, *ce.Error) {
	return r.cache.UseEmailVerification(ctx, token)
}

func (r *tokenRepository) SetPasswordReset(ctx context.Context, data *models.SetPasswordResetToken) *ce.Error {
	return r.cache.SetPasswordReset(ctx, data)
}

func (r *tokenRepository) UsePasswordReset(ctx context.Context, token string) (uint64, *ce.Error) {
	return r.cache.UsePasswordReset(ctx, token)
}

func (r *tokenRepository) IsPasswordResetValid(ctx context.Context, token string) (bool, *ce.Error) {
	return r.cache.IsPasswordResetValid(ctx, token)
}
