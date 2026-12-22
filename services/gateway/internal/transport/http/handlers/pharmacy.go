package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/clients"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/constants"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/models"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/transport/http/dtos"
	cst "github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/cookie"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
)

type PharmacyHandler struct {
	phc    clients.PharmacyClient
	ac     clients.AuthClient
	cookie *cookie.Cookie
	logger *logger.Logger
}

func NewPharmacyHandler(
	phc clients.PharmacyClient,
	ac clients.AuthClient,
	c *cookie.Cookie,
	l *logger.Logger,
) *PharmacyHandler {
	return &PharmacyHandler{
		phc:    phc,
		ac:     ac,
		cookie: c,
		logger: l,
	}
}

func (h *PharmacyHandler) CreatePharmacy(ctx *gin.Context) {
	var payload dtos.CreatePharmacyRequest
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ce.NewError(ce.CodeInvalidPayload, ce.MsgInvalidPayload, err).Bind(ctx)
		return
	}

	authCtx := utils.CtxAuth(ctx.Request.Context())
	if authCtx == nil {
		ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		).Bind(
			ctx,
		)
		return
	}

	// Pharmacy Creation
	p, err := h.phc.CreatePharmacy(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
			cst.MDKeyAuthID, strconv.FormatUint(authCtx.AuthID, 10),
			cst.MDKeyRole, string(authCtx.Role),
			cst.MDKeyIsVerified, strconv.FormatBool(authCtx.IsEmailVerified),
		),
		&models.CreatePharmacyReq{
			Name:         payload.Name,
			LegalName:    payload.LegalName,
			Description:  payload.Description,
			OnlineHours:  payload.OnlineHours,
			Country:      payload.Country,
			Subdivision1: payload.Subdivision1,
			Subdivision2: payload.Subdivision2,
			Subdivision3: payload.Subdivision3,
			Subdivision4: payload.Subdivision4,
			Street:       payload.Street,
			PostalCode:   payload.PostalCode,
			Latitude:     payload.Latitude,
			Longitude:    payload.Longitude,
			Email:        payload.Email,
			Phone:        payload.Phone,
			Website:      payload.Website,
			Whatsapp:     payload.Whatsapp,
		},
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	// Auth Token Rotation
	refreshToken, getErr := ctx.Cookie(constants.CookieKeyRefreshToken)
	if getErr == nil {
		token := strings.TrimSpace(refreshToken)
		if token != "" {
			at, err := h.ac.RotateAuthToken(
				utils.CtxWithMetadata(
					ctx.Request.Context(),
				),
				token,
			)
			if err == nil {
				if at != nil && at.RefreshToken != nil {
					var duration int
					if payload.RememberMe {
						duration = int(at.RefreshToken.ExpiresInS)
					}

					h.cookie.Set(
						ctx,
						constants.CookieKeyRefreshToken,
						at.RefreshToken.Token,
						"/",
						duration,
					)
				}

				utils.SetHTTPResponse(
					ctx,
					http.StatusCreated,
					"Pharmacy created successfully",
					dtos.CreatePharmacyResponse{
						Pharmacy:    h.toPharmacy(p),
						AccessToken: h.toAccessToken(at),
					},
					nil,
				)

				return
			}

			h.logger.Warn(
				ctx,
				"created pharmacy. failed to rotate auth token",
				err.Append(
					logger.NewField("auth_id", authCtx.AuthID),
					logger.NewField("pharmacy_id", p.ID.String()),
					logger.NewField("error_code", err.Code()),
					logger.NewField("error", err.Unwrap()),
				).Fields()...,
			)
		}
	}

	utils.SetHTTPResponse(
		ctx,
		http.StatusCreated,
		"Pharmacy created successfully",
		dtos.CreatePharmacyResponse{
			Pharmacy: h.toPharmacy(p),
		},
		nil,
	)
}

func (h *PharmacyHandler) GetPharmacyBySlug(ctx *gin.Context) {
	slug := strings.TrimSpace(ctx.Param(constants.URLParamPharmacySlug))
	if slug == "" {
		ce.NewError(
			ce.CodeInvalidParams,
			ce.MsgInvalidParams,
			errors.New("pharmacy_slug is empty"),
		).Bind(
			ctx,
		)
		return
	}

	p, err := h.phc.GetPharmacyBySlug(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
		),
		slug,
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	utils.SetHTTPResponse(
		ctx,
		http.StatusOK,
		"Pharmacy retrieved successfully",
		dtos.GetPharmacyBySlugResponse{
			Pharmacy: h.toPharmacy(p),
		},
		nil,
	)
}

func (h *PharmacyHandler) GetMe(ctx *gin.Context) {
	authCtx := utils.CtxAuth(ctx.Request.Context())
	if authCtx == nil {
		ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		).Bind(
			ctx,
		)
		return
	}

	p, err := h.phc.GetMe(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
			cst.MDKeyAuthID, strconv.FormatUint(authCtx.AuthID, 10),
			cst.MDKeyRole, string(authCtx.Role),
			cst.MDKeyIsVerified, strconv.FormatBool(authCtx.IsEmailVerified),
		),
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	utils.SetHTTPResponse(
		ctx,
		http.StatusOK,
		"Pharmacy retrieved successfully",
		dtos.PharmacyGetMeResponse{
			Pharmacy: h.toPharmacy(p),
		},
		nil,
	)
}

func (h *PharmacyHandler) GetAllPharmacies(ctx *gin.Context) {
	var params dtos.GetAllPharmaciesRequest
	if err := ctx.ShouldBindQuery(&params); err != nil {
		ce.NewError(ce.CodeInvalidParams, ce.MsgInvalidParams, err).Bind(ctx)
		return
	}

	limit := params.Limit
	if limit < 1 {
		limit = cst.PageDefaultLimitPharmacy
	} else if limit > cst.PageMaxLimitPharmacy {
		limit = cst.PageMaxLimitPharmacy
	}

	pss, nextCursor, hasMore, err := h.phc.GetAllPharmacies(
		utils.CtxWithOptionalAuth(
			ctx.Request.Context(),
		),
		&models.GetAllPharmaciesReq{
			Latitude:  params.Latitude,
			Longitude: params.Longitude,

			Cursor: utils.TrimSpacePtr(params.Cursor),
			Limit:  limit,
		},
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	pharmacies := make([]dtos.PharmacySummary, 0, len(pss))
	for _, ps := range pss {
		pharmacies = append(pharmacies, *h.toPharmacySummary(&ps))
	}

	utils.SetHTTPResponse(
		ctx,
		http.StatusOK,
		"Pharmacies retrieved successfully",
		dtos.GetAllPharmaciesResponse{
			Pharmacies: pharmacies,
		},
		&utils.Pagination{
			NextCursor: &nextCursor,
			HasMore:    &hasMore,
		},
	)
}

func (h *PharmacyHandler) UpdatePharmacy(ctx *gin.Context) {
	var payload dtos.UpdatePharmacyRequest
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ce.NewError(ce.CodeInvalidPayload, ce.MsgInvalidPayload, err).Bind(ctx)
		return
	}

	authCtx := utils.CtxAuth(ctx.Request.Context())
	if authCtx == nil {
		ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		).Bind(
			ctx,
		)
		return
	}

	p, err := h.phc.UpdatePharmacy(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
			cst.MDKeyAuthID, strconv.FormatUint(authCtx.AuthID, 10),
			cst.MDKeyRole, string(authCtx.Role),
			cst.MDKeyIsVerified, strconv.FormatBool(authCtx.IsEmailVerified),
		),
		&models.UpdatePharmacyReq{
			Name:         payload.Name,
			LegalName:    payload.LegalName,
			Description:  payload.Description,
			OnlineHours:  payload.OnlineHours,
			Country:      payload.Country,
			Subdivision1: payload.Subdivision1,
			Subdivision2: payload.Subdivision2,
			Subdivision3: payload.Subdivision3,
			Subdivision4: payload.Subdivision4,
			Street:       payload.Street,
			PostalCode:   payload.PostalCode,
			Latitude:     payload.Latitude,
			Longitude:    payload.Longitude,
			Email:        payload.Email,
			Phone:        payload.Phone,
			Website:      payload.Website,
			Whatsapp:     payload.Whatsapp,
		},
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	utils.SetHTTPResponse(
		ctx,
		http.StatusOK,
		"Pharmacy updated successfully",
		dtos.UpdatePharmacyResponse{
			Pharmacy: h.toPharmacy(p),
		},
		nil,
	)
}

func (h *PharmacyHandler) UpdatePharmacyAvatar(ctx *gin.Context) {
	var payload dtos.UpdatePharmacyAvatarRequest
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ce.NewError(ce.CodeInvalidPayload, ce.MsgInvalidPayload, err).Bind(ctx)
		return
	}

	authCtx := utils.CtxAuth(ctx.Request.Context())
	if authCtx == nil {
		ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		).Bind(
			ctx,
		)
		return
	}
	if authCtx.PharmacyID == nil {
		ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("pharmacy_id missing from auth context"),
		).Bind(
			ctx,
		)
		return
	}

	p, err := h.phc.UpdatePharmacyAvatar(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
			cst.MDKeyAuthID, strconv.FormatUint(authCtx.AuthID, 10),
			cst.MDKeyRole, string(authCtx.Role),
			cst.MDKeyIsVerified, strconv.FormatBool(authCtx.IsEmailVerified),
			cst.MDKeyPharmacyID, authCtx.PharmacyID.String(),
		),
		payload.AvatarURL,
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	utils.SetHTTPResponse(
		ctx,
		http.StatusOK,
		"Avatar updated successfully",
		dtos.UpdatePharmacyAvatarResponse{
			Pharmacy: h.toPharmacy(p),
		},
		nil,
	)
}

func (h *PharmacyHandler) UpdatePharmacyBanner(ctx *gin.Context) {
	var payload dtos.UpdatePharmacyBannerRequest
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ce.NewError(ce.CodeInvalidPayload, ce.MsgInvalidPayload, err).Bind(ctx)
		return
	}

	authCtx := utils.CtxAuth(ctx.Request.Context())
	if authCtx == nil {
		ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		).Bind(
			ctx,
		)
		return
	}
	if authCtx.PharmacyID == nil {
		ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("pharmacy_id missing from auth context"),
		).Bind(
			ctx,
		)
		return
	}

	p, err := h.phc.UpdatePharmacyBanner(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
			cst.MDKeyAuthID, strconv.FormatUint(authCtx.AuthID, 10),
			cst.MDKeyRole, string(authCtx.Role),
			cst.MDKeyIsVerified, strconv.FormatBool(authCtx.IsEmailVerified),
			cst.MDKeyPharmacyID, authCtx.PharmacyID.String(),
		),
		payload.BannerURL,
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	utils.SetHTTPResponse(
		ctx,
		http.StatusOK,
		"Banner updated successfully",
		dtos.UpdatePharmacyBannerResponse{
			Pharmacy: h.toPharmacy(p),
		},
		nil,
	)
}

func (h *PharmacyHandler) VerifyPharmacy(ctx *gin.Context) {
	pharmacyID := strings.TrimSpace(ctx.Param(constants.URLParamPharmacyID))
	if pharmacyID == "" {
		ce.NewError(
			ce.CodeInvalidParams,
			ce.MsgInvalidParams,
			errors.New("pharmacy_id is empty"),
		).Bind(
			ctx,
		)
		return
	}

	authCtx := utils.CtxAuth(ctx.Request.Context())
	if authCtx == nil {
		ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		).Bind(
			ctx,
		)
		return
	}

	err := h.phc.VerifyPharmacy(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
			cst.MDKeyAuthID, strconv.FormatUint(authCtx.AuthID, 10),
			cst.MDKeyRole, string(authCtx.Role),
			cst.MDKeyIsVerified, strconv.FormatBool(authCtx.IsEmailVerified),
		),
		pharmacyID,
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	utils.SetHTTPResponse[any](
		ctx,
		http.StatusOK,
		"Pharmacy verified successfully",
		nil,
		nil,
	)
}

func (h *PharmacyHandler) toPharmacy(p *models.Pharmacy) *dtos.Pharmacy {
	if p == nil {
		return nil
	}
	return &dtos.Pharmacy{
		ID:            p.ID.String(),
		Name:          p.Name,
		LegalName:     p.LegalName,
		Slug:          p.Slug,
		Description:   p.Description,
		Status:        p.Status,
		IsOperational: p.IsOperational,
		OnlineHours:   p.OnlineHours,
		Country:       p.Country,
		Subdivision1:  p.Subdivision1,
		Subdivision2:  p.Subdivision2,
		Subdivision3:  p.Subdivision3,
		Subdivision4:  p.Subdivision4,
		Street:        p.Street,
		PostalCode:    p.PostalCode,
		Latitude:      p.Latitude,
		Longitude:     p.Longitude,
		Email:         p.Email,
		Phone:         p.Phone,
		Website:       p.Website,
		Whatsapp:      p.Whatsapp,
		AvatarURL:     p.AvatarURL,
		BannerURL:     p.BannerURL,
		VerifiedAt:    p.VerifiedAt,
		CreatedAt:     p.CreatedAt,
	}
}

func (h *PharmacyHandler) toPharmacySummary(ps *models.PharmacySummary) *dtos.PharmacySummary {
	if ps == nil {
		return nil
	}
	return &dtos.PharmacySummary{
		ID:          ps.ID.String(),
		Name:        ps.Name,
		Slug:        ps.Slug,
		OnlineHours: ps.OnlineHours,
		DistanceM:   ps.DistanceM,
		AvatarURL:   ps.AvatarURL,
		CreatedAt:   ps.CreatedAt,
	}
}

func (h *PharmacyHandler) toAccessToken(at *models.AuthToken) *dtos.AccessToken {
	if at == nil || at.AccessToken == nil {
		return nil
	}
	return &dtos.AccessToken{
		Token:      at.AccessToken.Token,
		ExpiresInS: at.AccessToken.ExpiresInS,
	}
}
