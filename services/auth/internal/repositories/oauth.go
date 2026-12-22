package repositories

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/auth/internal/models"
	"github.com/ritchieridanko/apotekly/services/auth/internal/repositories/cache"
	"github.com/ritchieridanko/apotekly/services/auth/internal/repositories/database"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
)

type OAuthRepository interface {
	Create(ctx context.Context, data *models.CreateOAuth) (err *ce.Error)
	SetState(ctx context.Context, data *models.SetOAuthState) (err *ce.Error)
	UseState(ctx context.Context, state string) (provider string, err *ce.Error)
}

type oAuthRepository struct {
	cache    cache.OAuthCache
	database database.OAuthDatabase
}

func NewOAuthRepository(cc cache.OAuthCache, db database.OAuthDatabase) OAuthRepository {
	return &oAuthRepository{cache: cc, database: db}
}

func (r *oAuthRepository) Create(ctx context.Context, data *models.CreateOAuth) *ce.Error {
	return r.database.Create(ctx, data)
}

func (r *oAuthRepository) SetState(ctx context.Context, data *models.SetOAuthState) *ce.Error {
	return r.cache.SetState(ctx, data)
}

func (r *oAuthRepository) UseState(ctx context.Context, state string) (string, *ce.Error) {
	return r.cache.UseState(ctx, state)
}
