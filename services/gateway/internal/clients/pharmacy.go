package clients

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/gateway/internal/models"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/contract/apis/v1"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/types/known/emptypb"
)

var pharmacyLogField logger.Field = logger.NewField("service", "pharmacy")

type PharmacyClient interface {
	CreatePharmacy(ctx context.Context, req *models.CreatePharmacyReq) (p *models.Pharmacy, err *ce.Error)
	GetPharmacyBySlug(ctx context.Context, slug string) (p *models.Pharmacy, err *ce.Error)
	GetMe(ctx context.Context) (p *models.Pharmacy, err *ce.Error)
	GetAllPharmacies(ctx context.Context, req *models.GetAllPharmaciesReq) (pss []models.PharmacySummary, nextCursor string, hasMore bool, err *ce.Error)
	UpdatePharmacy(ctx context.Context, req *models.UpdatePharmacyReq) (p *models.Pharmacy, err *ce.Error)
	UpdatePharmacyAvatar(ctx context.Context, avatarURL string) (p *models.Pharmacy, err *ce.Error)
	UpdatePharmacyBanner(ctx context.Context, bannerURL string) (p *models.Pharmacy, err *ce.Error)
	VerifyPharmacy(ctx context.Context, pharmacyID string) (err *ce.Error)
}

type pharmacyClient struct {
	client apis.PharmacyServiceClient
	tracer trace.Tracer
}

func NewPharmacyClient(c apis.PharmacyServiceClient, t trace.Tracer) PharmacyClient {
	return &pharmacyClient{client: c, tracer: t}
}

func (c *pharmacyClient) CreatePharmacy(ctx context.Context, req *models.CreatePharmacyReq) (*models.Pharmacy, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "CreatePharmacy", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.CreatePharmacy(
		ctx,
		&apis.CreatePharmacyRequest{
			Name:          req.Name,
			LegalName:     req.LegalName,
			Description:   req.Description,
			OnlineHours:   utils.ToByte(req.OnlineHours),
			Country:       req.Country,
			Subdivision_1: req.Subdivision1,
			Subdivision_2: req.Subdivision2,
			Subdivision_3: req.Subdivision3,
			Subdivision_4: req.Subdivision4,
			Street:        req.Street,
			PostalCode:    req.PostalCode,
			Latitude:      req.Latitude,
			Longitude:     req.Longitude,
			Email:         req.Email,
			Phone:         req.Phone,
			Website:       req.Website,
			Whatsapp:      req.Whatsapp,
		},
	)
	if err != nil {
		return nil, ce.ToError(err).Append(pharmacyLogField)
	}
	return c.toPharmacy(resp.GetPharmacy()), nil
}

func (c *pharmacyClient) GetPharmacyBySlug(ctx context.Context, slug string) (*models.Pharmacy, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "GetPharmacyBySlug", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.GetPharmacyBySlug(
		ctx,
		&apis.GetPharmacyBySlugRequest{
			Slug: slug,
		},
	)
	if err != nil {
		return nil, ce.ToError(err).Append(pharmacyLogField)
	}
	return c.toPharmacy(resp.GetPharmacy()), nil
}

func (c *pharmacyClient) GetMe(ctx context.Context) (*models.Pharmacy, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "PharmacyGetMe", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.GetMe(ctx, &emptypb.Empty{})
	if err != nil {
		return nil, ce.ToError(err).Append(pharmacyLogField)
	}
	return c.toPharmacy(resp.GetPharmacy()), nil
}

func (c *pharmacyClient) GetAllPharmacies(ctx context.Context, req *models.GetAllPharmaciesReq) ([]models.PharmacySummary, string, bool, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "GetAllPharmacies", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.GetAllPharmacies(
		ctx,
		&apis.GetAllPharmaciesRequest{
			Latitude:  req.Latitude,
			Longitude: req.Longitude,

			Cursor: req.Cursor,
			Limit:  int32(req.Limit),
		},
	)
	if err != nil {
		return nil, "", false, ce.ToError(err).Append(pharmacyLogField)
	}

	pss := make([]models.PharmacySummary, 0, len(resp.GetPharmacies()))
	for _, ps := range resp.GetPharmacies() {
		if ps == nil {
			continue
		}

		pss = append(pss, *c.toPharmacySummary(ps))
	}

	return pss, resp.GetNextCursor(), resp.GetHasMore(), nil
}

func (c *pharmacyClient) UpdatePharmacy(ctx context.Context, req *models.UpdatePharmacyReq) (*models.Pharmacy, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "UpdatePharmacy", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.UpdatePharmacy(
		ctx,
		&apis.UpdatePharmacyRequest{
			Name:          req.Name,
			LegalName:     req.LegalName,
			Description:   req.Description,
			OnlineHours:   utils.ToByte(req.OnlineHours),
			Country:       req.Country,
			Subdivision_1: req.Subdivision1,
			Subdivision_2: req.Subdivision2,
			Subdivision_3: req.Subdivision3,
			Subdivision_4: req.Subdivision4,
			Street:        req.Street,
			PostalCode:    req.PostalCode,
			Latitude:      req.Latitude,
			Longitude:     req.Longitude,
			Email:         req.Email,
			Phone:         req.Phone,
			Website:       req.Website,
			Whatsapp:      req.Whatsapp,
		},
	)
	if err != nil {
		return nil, ce.ToError(err).Append(pharmacyLogField)
	}
	return c.toPharmacy(resp.GetPharmacy()), nil
}

func (c *pharmacyClient) UpdatePharmacyAvatar(ctx context.Context, avatarURL string) (*models.Pharmacy, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "UpdatePharmacyAvatar", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.UpdatePharmacyAvatar(
		ctx,
		&apis.UpdatePharmacyAvatarRequest{
			AvatarUrl: avatarURL,
		},
	)
	if err != nil {
		return nil, ce.ToError(err).Append(pharmacyLogField)
	}
	return c.toPharmacy(resp.GetPharmacy()), nil
}

func (c *pharmacyClient) UpdatePharmacyBanner(ctx context.Context, bannerURL string) (*models.Pharmacy, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "UpdatePharmacyBanner", constants.TraceAttrClient)
	defer span.End()

	resp, err := c.client.UpdatePharmacyBanner(
		ctx,
		&apis.UpdatePharmacyBannerRequest{
			BannerUrl: bannerURL,
		},
	)
	if err != nil {
		return nil, ce.ToError(err).Append(pharmacyLogField)
	}
	return c.toPharmacy(resp.GetPharmacy()), nil
}

func (c *pharmacyClient) VerifyPharmacy(ctx context.Context, pharmacyID string) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "VerifyPharmacy", constants.TraceAttrClient)
	defer span.End()

	_, err := c.client.VerifyPharmacy(
		ctx,
		&apis.VerifyPharmacyRequest{
			PharmacyId: pharmacyID,
		},
	)
	if err != nil {
		return ce.ToError(err).Append(pharmacyLogField)
	}
	return nil
}

func (c *pharmacyClient) toPharmacy(p *apis.Pharmacy) *models.Pharmacy {
	if p == nil {
		return nil
	}
	return &models.Pharmacy{
		ID:            utils.ToUUID(p.GetId()),
		Name:          p.GetName(),
		LegalName:     p.LegalName,
		Slug:          p.GetSlug(),
		Description:   p.Description,
		Status:        p.GetStatus(),
		IsOperational: p.GetIsOperational(),
		OnlineHours:   utils.ToJSON(p.GetOnlineHours()),
		Country:       p.GetCountry(),
		Subdivision1:  p.Subdivision_1,
		Subdivision2:  p.Subdivision_2,
		Subdivision3:  p.Subdivision_3,
		Subdivision4:  p.Subdivision_4,
		Street:        p.GetStreet(),
		PostalCode:    p.GetPostalCode(),
		Latitude:      p.GetLatitude(),
		Longitude:     p.GetLongitude(),
		Email:         p.Email,
		Phone:         p.Phone,
		Website:       p.Website,
		Whatsapp:      p.Whatsapp,
		AvatarURL:     p.AvatarUrl,
		BannerURL:     p.BannerUrl,
		VerifiedAt:    utils.ToTime(p.GetVerifiedAt()),
		CreatedAt:     utils.ToTime(p.GetCreatedAt()),
	}
}

func (c *pharmacyClient) toPharmacySummary(ps *apis.PharmacySummary) *models.PharmacySummary {
	if ps == nil {
		return nil
	}
	return &models.PharmacySummary{
		ID:          utils.ToUUID(ps.GetId()),
		Name:        ps.GetName(),
		Slug:        ps.GetSlug(),
		OnlineHours: utils.ToJSON(ps.GetOnlineHours()),
		DistanceM:   ps.DistanceM,
		AvatarURL:   ps.AvatarUrl,
		CreatedAt:   utils.ToTime(ps.GetCreatedAt()),
	}
}
