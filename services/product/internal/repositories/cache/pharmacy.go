package cache

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/ritchieridanko/apotekly/services/product/internal/constants"
	"github.com/ritchieridanko/apotekly/services/product/internal/models"
	ct "github.com/ritchieridanko/apotekly/services/shared/constants"
	cc "github.com/ritchieridanko/apotekly/services/shared/infra/cache"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"go.opentelemetry.io/otel/trace"
)

type PharmacyCache interface {
	SetIDBySlug(ctx context.Context, data *models.SetPharmacyIDBySlug) (err *ce.Error)
	GetIDBySlug(ctx context.Context, slug string) (pharmacyID uuid.UUID, err *ce.Error)
}

type pharmacyCache struct {
	cache  *cc.Cache
	tracer trace.Tracer
}

func NewPharmacyCache(cc *cc.Cache, t trace.Tracer) PharmacyCache {
	return &pharmacyCache{cache: cc, tracer: t}
}

func (c *pharmacyCache) SetIDBySlug(ctx context.Context, data *models.SetPharmacyIDBySlug) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "SetPharmacyIDBySlug", ct.TraceAttrCache)
	defer span.End()

	err := c.cache.Set(
		ctx,
		constants.CachePrefixPharmacy+":"+data.Slug,
		data.PharmacyID.String(),
		data.Duration,
	)
	if err != nil {
		return ce.NewError(
			ce.CodeCacheCommandExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to set pharmacy id by slug: %w", err),
		)
	}
	return nil
}

func (c *pharmacyCache) GetIDBySlug(ctx context.Context, slug string) (uuid.UUID, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "GetPharmacyIDBySlug", ct.TraceAttrCache)
	defer span.End()

	res, err := c.cache.Get(
		ctx,
		constants.CachePrefixPharmacy+":"+slug,
	)
	if err != nil {
		if errors.Is(err, ce.ErrCacheNoResult) {
			return uuid.Nil, nil
		}
		return uuid.Nil, ce.NewError(
			ce.CodeCacheCommandExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to get pharmacy id by slug: %w", err),
		)
	}

	value, err := uuid.Parse(res)
	if err != nil {
		return uuid.Nil, ce.NewError(
			ce.CodeUUIDMalformed,
			ce.MsgInternalServer,
			fmt.Errorf("failed to get pharmacy id by slug: %w", err),
		)
	}

	return value, nil
}
