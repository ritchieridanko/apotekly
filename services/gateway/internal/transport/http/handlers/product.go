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
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
)

type ProductHandler struct {
	prc clients.ProductClient
}

func NewProductHandler(prc clients.ProductClient) *ProductHandler {
	return &ProductHandler{prc: prc}
}

func (h *ProductHandler) CreateProduct(ctx *gin.Context) {
	var payload dtos.CreateProductRequest
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ce.NewError(ce.CodeInvalidPayload, ce.MsgInvalidPayload, err).Bind(ctx)
		return
	}

	images := make([]models.ProductImageReq, 0, len(payload.Images))
	for _, image := range payload.Images {
		images = append(images, *h.toProductImageReq(&image))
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

	p, err := h.prc.CreateProduct(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
			cst.MDKeyAuthID, strconv.FormatUint(authCtx.AuthID, 10),
			cst.MDKeyRole, string(authCtx.Role),
			cst.MDKeyIsVerified, strconv.FormatBool(authCtx.IsEmailVerified),
			cst.MDKeyPharmacyID, authCtx.PharmacyID.String(),
		),
		&models.CreateProductReq{
			BrandName:      payload.BrandName,
			GenericName:    payload.GenericName,
			Description:    payload.Description,
			RequiresRX:     payload.RequiresRX,
			DosageForm:     payload.DosageForm,
			Strength:       payload.Strength,
			PackUnit:       payload.PackUnit,
			PackSize:       payload.PackSize,
			HeightCM:       payload.HeightCM,
			LengthCM:       payload.LengthCM,
			WidthCM:        payload.WidthCM,
			WeightG:        payload.WeightG,
			Price:          payload.Price,
			Currency:       payload.Currency,
			Quantity:       payload.Quantity,
			IsActive:       payload.IsActive,
			ManufacturedBy: payload.ManufacturedBy,
			ManufacturedIn: payload.ManufacturedIn,
			RegAuthority:   payload.RegAuthority,
			RegIdentifier:  payload.RegIdentifier,
			Images:         images,
		},
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	utils.SetHTTPResponse(
		ctx,
		http.StatusCreated,
		"Product created successfully",
		dtos.CreateProductResponse{
			Product: h.toProduct(p),
		},
		nil,
	)
}

func (h *ProductHandler) GetProductBySlug(ctx *gin.Context) {
	productSlug := strings.TrimSpace(ctx.Param(constants.URLParamProductSlug))
	if productSlug == "" {
		ce.NewError(
			ce.CodeInvalidParams,
			ce.MsgInvalidParams,
			errors.New("product_slug is empty"),
		).Bind(
			ctx,
		)
		return
	}

	pharmacySlug := strings.TrimSpace(ctx.Param(constants.URLParamPharmacySlug))
	if pharmacySlug == "" {
		ce.NewError(
			ce.CodeInvalidParams,
			ce.MsgInvalidParams,
			errors.New("pharmacy_slug is empty"),
		).Bind(
			ctx,
		)
		return
	}

	p, err := h.prc.GetProductBySlug(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
		),
		&models.GetProductBySlugReq{
			ProductSlug:  productSlug,
			PharmacySlug: pharmacySlug,
		},
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	utils.SetHTTPResponse(
		ctx,
		http.StatusOK,
		"Product retrieved successfully",
		dtos.GetProductBySlugResponse{
			Product: h.toProduct(p),
		},
		nil,
	)
}

func (h *ProductHandler) UpdateProduct(ctx *gin.Context) {
	productID := strings.TrimSpace(ctx.Param(constants.URLParamProductID))
	if productID == "" {
		ce.NewError(
			ce.CodeInvalidParams,
			ce.MsgInvalidParams,
			errors.New("product_id is empty"),
		).Bind(
			ctx,
		)
		return
	}

	var payload dtos.UpdateProductRequest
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

	p, err := h.prc.UpdateProduct(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
			cst.MDKeyAuthID, strconv.FormatUint(authCtx.AuthID, 10),
			cst.MDKeyRole, string(authCtx.Role),
			cst.MDKeyIsVerified, strconv.FormatBool(authCtx.IsEmailVerified),
			cst.MDKeyPharmacyID, authCtx.PharmacyID.String(),
		),
		&models.UpdateProductReq{
			ProductID: productID,

			BrandName:      payload.BrandName,
			GenericName:    payload.GenericName,
			Description:    payload.Description,
			RequiresRX:     payload.RequiresRX,
			DosageForm:     payload.DosageForm,
			Strength:       payload.Strength,
			PackUnit:       payload.PackUnit,
			PackSize:       payload.PackSize,
			HeightCM:       payload.HeightCM,
			LengthCM:       payload.LengthCM,
			WidthCM:        payload.WidthCM,
			WeightG:        payload.WeightG,
			Price:          payload.Price,
			Currency:       payload.Currency,
			Quantity:       payload.Quantity,
			ManufacturedBy: payload.ManufacturedBy,
			ManufacturedIn: payload.ManufacturedIn,
			RegAuthority:   payload.RegAuthority,
			RegIdentifier:  payload.RegIdentifier,
		},
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	utils.SetHTTPResponse(
		ctx,
		http.StatusOK,
		"Product updated successfully",
		dtos.UpdateProductResponse{
			Product: h.toProduct(p),
		},
		nil,
	)
}

func (h *ProductHandler) DeleteProduct(ctx *gin.Context) {
	productID := strings.TrimSpace(ctx.Param(constants.URLParamProductID))
	if productID == "" {
		ce.NewError(
			ce.CodeInvalidParams,
			ce.MsgInvalidParams,
			errors.New("product_id is empty"),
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

	err := h.prc.DeleteProduct(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
			cst.MDKeyAuthID, strconv.FormatUint(authCtx.AuthID, 10),
			cst.MDKeyRole, string(authCtx.Role),
			cst.MDKeyIsVerified, strconv.FormatBool(authCtx.IsEmailVerified),
			cst.MDKeyPharmacyID, authCtx.PharmacyID.String(),
		),
		productID,
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	utils.SetHTTPResponse[any](ctx, http.StatusNoContent, "", nil, nil)
}

func (h *ProductHandler) toProduct(p *models.Product) *dtos.Product {
	if p == nil {
		return nil
	}

	images := make([]dtos.ProductImage, 0, len(p.Images))
	for _, image := range p.Images {
		images = append(images, *h.toProductImage(&image))
	}

	return &dtos.Product{
		ID:             p.ID.String(),
		PharmacyID:     p.PharmacyID.String(),
		BrandName:      p.BrandName,
		GenericName:    p.GenericName,
		Slug:           p.Slug,
		Description:    p.Description,
		RequiresRX:     p.RequiresRX,
		DosageForm:     p.DosageForm,
		Strength:       p.Strength,
		PackUnit:       p.PackUnit,
		PackSize:       p.PackSize,
		HeightCM:       p.HeightCM,
		LengthCM:       p.LengthCM,
		WidthCM:        p.WidthCM,
		WeightG:        p.WeightG,
		Price:          p.Price,
		Currency:       p.Currency,
		Quantity:       p.Quantity,
		IsActive:       p.IsActive,
		ManufacturedBy: p.ManufacturedBy,
		ManufacturedIn: p.ManufacturedIn,
		RegAuthority:   p.RegAuthority,
		RegIdentifier:  p.RegIdentifier,
		Images:         images,
		CreatedAt:      p.CreatedAt,
	}
}

func (h *ProductHandler) toProductImage(pi *models.ProductImage) *dtos.ProductImage {
	if pi == nil {
		return nil
	}
	return &dtos.ProductImage{
		ID:        pi.ID.String(),
		Name:      pi.Name,
		ImageURL:  pi.ImageURL,
		AltText:   pi.AltText,
		SortOrder: pi.SortOrder,
	}
}

func (h *ProductHandler) toProductImageReq(req *dtos.ProductImageRequest) *models.ProductImageReq {
	if req == nil {
		return nil
	}
	return &models.ProductImageReq{
		Name:     req.Name,
		ImageURL: req.ImageURL,
		AltText:  req.AltText,
	}
}
