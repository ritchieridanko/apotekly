package handlers

import (
	"context"

	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/models"
	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/usecases"
	"github.com/ritchieridanko/apotekly/services/shared/contract/apis/v1"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"google.golang.org/protobuf/types/known/emptypb"
)

type PharmacyHandler struct {
	apis.UnimplementedPharmacyServiceServer
	pu usecases.PharmacyUsecase
}

func NewPharmacyHandler(pu usecases.PharmacyUsecase) *PharmacyHandler {
	return &PharmacyHandler{pu: pu}
}

func (h *PharmacyHandler) CreatePharmacy(ctx context.Context, req *apis.CreatePharmacyRequest) (*apis.CreatePharmacyResponse, error) {
	p, err := h.pu.CreatePharmacy(
		ctx,
		&models.CreatePharmacyReq{
			Name:         req.GetName(),
			LegalName:    req.LegalName,
			Description:  req.Description,
			OnlineHours:  utils.ToJSON(req.GetOnlineHours()),
			Country:      req.GetCountry(),
			Subdivision1: req.Subdivision_1,
			Subdivision2: req.Subdivision_2,
			Subdivision3: req.Subdivision_3,
			Subdivision4: req.Subdivision_4,
			Street:       req.GetStreet(),
			PostalCode:   req.GetPostalCode(),
			Latitude:     req.GetLatitude(),
			Longitude:    req.GetLongitude(),
			Email:        req.Email,
			Phone:        req.Phone,
			Website:      req.Website,
			Whatsapp:     req.Whatsapp,
		},
	)
	if err != nil {
		return nil, err
	}
	return &apis.CreatePharmacyResponse{
		Pharmacy: h.toPharmacy(p),
	}, nil
}

func (h *PharmacyHandler) GetPharmacyBySlug(ctx context.Context, req *apis.GetPharmacyBySlugRequest) (*apis.GetPharmacyBySlugResponse, error) {
	p, err := h.pu.GetPharmacyBySlug(ctx, req.GetSlug())
	if err != nil {
		return nil, err
	}
	return &apis.GetPharmacyBySlugResponse{
		Pharmacy: h.toPharmacy(p),
	}, nil
}

func (h *PharmacyHandler) GetMe(ctx context.Context, req *emptypb.Empty) (*apis.PharmacyGetMeResponse, error) {
	p, err := h.pu.GetMe(ctx)
	if err != nil {
		return nil, err
	}
	return &apis.PharmacyGetMeResponse{
		Pharmacy: h.toPharmacy(p),
	}, nil
}

func (h *PharmacyHandler) GetAllPharmacies(ctx context.Context, req *apis.GetAllPharmaciesRequest) (*apis.GetAllPharmaciesResponse, error) {
	pss, nextCursor, hasMore, err := h.pu.GetAllPharmacies(
		ctx,
		&models.GetAllPharmaciesReq{
			Latitude:  req.Latitude,
			Longitude: req.Longitude,

			Cursor: req.Cursor,
			Limit:  int(req.GetLimit()),
		},
	)
	if err != nil {
		return nil, err
	}

	pharmacies := make([]*apis.PharmacySummary, 0, len(pss))
	for _, ps := range pss {
		pharmacies = append(pharmacies, h.toPharmacySummary(&ps))
	}
	return &apis.GetAllPharmaciesResponse{
		Pharmacies: pharmacies,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

func (h *PharmacyHandler) UpdatePharmacy(ctx context.Context, req *apis.UpdatePharmacyRequest) (*apis.UpdatePharmacyResponse, error) {
	p, err := h.pu.UpdatePharmacy(
		ctx,
		&models.UpdatePharmacyReq{
			Name:         req.Name,
			LegalName:    req.LegalName,
			Description:  req.Description,
			OnlineHours:  utils.ToJSON(req.GetOnlineHours()),
			Country:      req.Country,
			Subdivision1: req.Subdivision_1,
			Subdivision2: req.Subdivision_2,
			Subdivision3: req.Subdivision_3,
			Subdivision4: req.Subdivision_4,
			Street:       req.Street,
			PostalCode:   req.PostalCode,
			Latitude:     req.Latitude,
			Longitude:    req.Longitude,
			Email:        req.Email,
			Phone:        req.Phone,
			Website:      req.Website,
			Whatsapp:     req.Whatsapp,
		},
	)
	if err != nil {
		return nil, err
	}
	return &apis.UpdatePharmacyResponse{
		Pharmacy: h.toPharmacy(p),
	}, nil
}

func (h *PharmacyHandler) UpdatePharmacyAvatar(ctx context.Context, req *apis.UpdatePharmacyAvatarRequest) (*apis.UpdatePharmacyAvatarResponse, error) {
	p, err := h.pu.UpdatePharmacyAvatar(ctx, req.GetAvatarUrl())
	if err != nil {
		return nil, err
	}
	return &apis.UpdatePharmacyAvatarResponse{
		Pharmacy: h.toPharmacy(p),
	}, nil
}

func (h *PharmacyHandler) UpdatePharmacyBanner(ctx context.Context, req *apis.UpdatePharmacyBannerRequest) (*apis.UpdatePharmacyBannerResponse, error) {
	p, err := h.pu.UpdatePharmacyBanner(ctx, req.GetBannerUrl())
	if err != nil {
		return nil, err
	}
	return &apis.UpdatePharmacyBannerResponse{
		Pharmacy: h.toPharmacy(p),
	}, nil
}

func (h *PharmacyHandler) VerifyPharmacy(ctx context.Context, req *apis.VerifyPharmacyRequest) (*emptypb.Empty, error) {
	if err := h.pu.VerifyPharmacy(ctx, utils.ToUUID(req.GetPharmacyId())); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *PharmacyHandler) GetPharmacyID(ctx context.Context, req *apis.GetPharmacyIDRequest) (*apis.GetPharmacyIDResponse, error) {
	pharmacyID, err := h.pu.GetPharmacyID(ctx, req.GetAuthId())
	if err != nil {
		return nil, err
	}
	return &apis.GetPharmacyIDResponse{
		PharmacyId: pharmacyID.String(),
	}, nil
}

func (h *PharmacyHandler) GetPharmacyIDBySlug(ctx context.Context, req *apis.GetPharmacyIDBySlugRequest) (*apis.GetPharmacyIDBySlugResponse, error) {
	pharmacyID, err := h.pu.GetPharmacyIDBySlug(ctx, req.GetSlug())
	if err != nil {
		return nil, err
	}
	return &apis.GetPharmacyIDBySlugResponse{
		PharmacyId: pharmacyID.String(),
	}, nil
}

func (h *PharmacyHandler) GetPharmacyStatus(ctx context.Context, req *apis.GetPharmacyStatusRequest) (*apis.GetPharmacyStatusResponse, error) {
	status, err := h.pu.GetPharmacyStatus(ctx, req.GetAuthId())
	if err != nil {
		return nil, err
	}
	return &apis.GetPharmacyStatusResponse{
		Status: status,
	}, nil
}

func (h *PharmacyHandler) GetPharmacyStatusAndLocation(ctx context.Context, req *apis.GetPharmacyStatusAndLocationRequest) (*apis.GetPharmacyStatusAndLocationResponse, error) {
	status, location, err := h.pu.GetPharmacyStatusAndLocation(ctx, req.GetAuthId())
	if err != nil {
		return nil, err
	}
	return &apis.GetPharmacyStatusAndLocationResponse{
		Status:   status,
		Location: location,
	}, nil
}

func (h *PharmacyHandler) toPharmacy(p *models.Pharmacy) *apis.Pharmacy {
	if p == nil {
		return nil
	}
	return &apis.Pharmacy{
		Id:            p.ID.String(),
		Name:          p.Name,
		LegalName:     p.LegalName,
		Slug:          p.Slug,
		Description:   p.Description,
		Status:        p.Status,
		IsOperational: p.IsOperational,
		OnlineHours:   utils.ToByte(p.OnlineHours),
		Country:       utils.ToTitlecase(p.Country),
		Subdivision_1: utils.ToTitlecasePtr(p.Subdivision1),
		Subdivision_2: utils.ToTitlecasePtr(p.Subdivision2),
		Subdivision_3: utils.ToTitlecasePtr(p.Subdivision3),
		Subdivision_4: utils.ToTitlecasePtr(p.Subdivision4),
		Street:        p.Street,
		PostalCode:    p.PostalCode,
		Latitude:      p.Latitude,
		Longitude:     p.Longitude,
		Email:         p.Email,
		Phone:         p.Phone,
		Website:       p.Website,
		Whatsapp:      p.Whatsapp,
		AvatarUrl:     p.AvatarURL,
		BannerUrl:     p.BannerURL,
		VerifiedAt:    utils.ToTimestamp(p.VerifiedAt),
		CreatedAt:     utils.ToTimestamp(&p.CreatedAt),
	}
}

func (h *PharmacyHandler) toPharmacySummary(ps *models.PharmacySummary) *apis.PharmacySummary {
	if ps == nil {
		return nil
	}
	return &apis.PharmacySummary{
		Id:          ps.ID.String(),
		Name:        ps.Name,
		Slug:        ps.Slug,
		OnlineHours: utils.ToByte(ps.OnlineHours),
		DistanceM:   ps.DistanceM,
		AvatarUrl:   ps.AvatarURL,
		CreatedAt:   utils.ToTimestamp(&ps.CreatedAt),
	}
}
