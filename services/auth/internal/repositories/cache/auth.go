package cache

import (
	"context"
	"fmt"

	"github.com/ritchieridanko/apotekly/services/auth/internal/constants"
	ct "github.com/ritchieridanko/apotekly/services/shared/constants"
	cc "github.com/ritchieridanko/apotekly/services/shared/infra/cache"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"go.opentelemetry.io/otel/trace"
)

type AuthCache interface {
	ReleaseEmailReservation(ctx context.Context, email string) (err *ce.Error)
	IsEmailReserved(ctx context.Context, email string) (reserved bool, err *ce.Error)
}

type authCache struct {
	cache  *cc.Cache
	tracer trace.Tracer
}

func NewAuthCache(cc *cc.Cache, t trace.Tracer) AuthCache {
	return &authCache{cache: cc, tracer: t}
}

func (c *authCache) ReleaseEmailReservation(ctx context.Context, email string) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "ReleaseEmailReservation", ct.TraceAttrCache)
	defer span.End()

	err := c.cache.Delete(
		ctx,
		constants.CachePrefixEmailReservation+":"+email,
	)
	if err != nil {
		return ce.NewError(
			ce.CodeCacheCommandExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to release email reservation: %w", err),
		)
	}
	return nil
}

func (c *authCache) IsEmailReserved(ctx context.Context, email string) (bool, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "CheckIsEmailReserved", ct.TraceAttrCache)
	defer span.End()

	exists, err := c.cache.Exists(
		ctx,
		constants.CachePrefixEmailReservation+":"+email,
	)
	if err != nil {
		return false, ce.NewError(
			ce.CodeCacheCommandExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to check if email is reserved: %w", err),
		)
	}
	return exists, nil
}
