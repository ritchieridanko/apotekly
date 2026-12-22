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

type ProductImageHandler struct {
	pic clients.ProductImageClient
}

func NewProductImageHandler(pic clients.ProductImageClient) *ProductImageHandler {
	return &ProductImageHandler{pic: pic}
}

func (h *ProductImageHandler) UploadProductImages(ctx *gin.Context) {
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

	var payload dtos.UploadProductImagesRequest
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

	pis, err := h.pic.UploadProductImages(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
			cst.MDKeyAuthID, strconv.FormatUint(authCtx.AuthID, 10),
			cst.MDKeyRole, string(authCtx.Role),
			cst.MDKeyIsVerified, strconv.FormatBool(authCtx.IsEmailVerified),
			cst.MDKeyPharmacyID, authCtx.PharmacyID.String(),
		),
		&models.UploadProductImagesReq{
			ProductID: productID,

			Images: images,
		},
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	productImages := make([]dtos.ProductImage, 0, len(pis))
	for _, pi := range pis {
		productImages = append(productImages, *h.toProductImage(&pi))
	}

	utils.SetHTTPResponse(
		ctx,
		http.StatusCreated,
		"Product images uploaded successfully",
		dtos.UploadProductImagesResponse{
			ProductImages: productImages,
		},
		nil,
	)
}

func (h *ProductImageHandler) GetAllProductImages(ctx *gin.Context) {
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

	pis, err := h.pic.GetAllProductImages(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
		),
		productID,
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	productImages := make([]dtos.ProductImage, 0, len(pis))
	for _, pi := range pis {
		productImages = append(productImages, *h.toProductImage(&pi))
	}

	utils.SetHTTPResponse(
		ctx,
		http.StatusOK,
		"Product images retrieved successfully",
		dtos.GetAllProductImagesResponse{
			ProductImages: productImages,
		},
		nil,
	)
}

func (h *ProductImageHandler) UpdateProductImage(ctx *gin.Context) {
	productImageID := strings.TrimSpace(ctx.Param(constants.URLParamProductImageID))
	if productImageID == "" {
		ce.NewError(
			ce.CodeInvalidParams,
			ce.MsgInvalidParams,
			errors.New("product_image_id is empty"),
		).Bind(
			ctx,
		)
		return
	}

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

	var payload dtos.UpdateProductImageRequest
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

	pi, err := h.pic.UpdateProductImage(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
			cst.MDKeyAuthID, strconv.FormatUint(authCtx.AuthID, 10),
			cst.MDKeyRole, string(authCtx.Role),
			cst.MDKeyIsVerified, strconv.FormatBool(authCtx.IsEmailVerified),
			cst.MDKeyPharmacyID, authCtx.PharmacyID.String(),
		),
		&models.UpdateProductImageReq{
			ProductImageID: productImageID,
			ProductID:      productID,

			Name:    payload.Name,
			AltText: payload.AltText,
		},
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	utils.SetHTTPResponse(
		ctx,
		http.StatusOK,
		"Product image updated successfully",
		dtos.UpdateProductImageResponse{
			ProductImage: h.toProductImage(pi),
		},
		nil,
	)
}

func (h *ProductImageHandler) ReorderProductImage(ctx *gin.Context) {
	productImageID := strings.TrimSpace(ctx.Param(constants.URLParamProductImageID))
	if productImageID == "" {
		ce.NewError(
			ce.CodeInvalidParams,
			ce.MsgInvalidParams,
			errors.New("product_image_id is empty"),
		).Bind(
			ctx,
		)
		return
	}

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

	var payload dtos.ReorderProductImageRequest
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

	pi, err := h.pic.ReorderProductImage(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
			cst.MDKeyAuthID, strconv.FormatUint(authCtx.AuthID, 10),
			cst.MDKeyRole, string(authCtx.Role),
			cst.MDKeyIsVerified, strconv.FormatBool(authCtx.IsEmailVerified),
			cst.MDKeyPharmacyID, authCtx.PharmacyID.String(),
		),
		&models.ReorderProductImageReq{
			ProductImageID: productImageID,
			ProductID:      productID,

			NewSortOrder: payload.NewSortOrder,
		},
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	utils.SetHTTPResponse(
		ctx,
		http.StatusOK,
		"Product image reordered successfully",
		dtos.ReorderProductImageResponse{
			ProductImage: h.toProductImage(pi),
		},
		nil,
	)
}

func (h *ProductImageHandler) DeleteProductImage(ctx *gin.Context) {
	productImageID := strings.TrimSpace(ctx.Param(constants.URLParamProductImageID))
	if productImageID == "" {
		ce.NewError(
			ce.CodeInvalidParams,
			ce.MsgInvalidParams,
			errors.New("product_image_id is empty"),
		).Bind(
			ctx,
		)
		return
	}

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

	err := h.pic.DeleteProductImage(
		utils.CtxWithMetadata(
			ctx.Request.Context(),
			cst.MDKeyAuthID, strconv.FormatUint(authCtx.AuthID, 10),
			cst.MDKeyRole, string(authCtx.Role),
			cst.MDKeyIsVerified, strconv.FormatBool(authCtx.IsEmailVerified),
			cst.MDKeyPharmacyID, authCtx.PharmacyID.String(),
		),
		&models.DeleteProductImageReq{
			ProductImageID: productImageID,
			ProductID:      productID,
		},
	)
	if err != nil {
		err.Bind(ctx)
		return
	}

	utils.SetHTTPResponse[any](ctx, http.StatusNoContent, "", nil, nil)
}

func (h *ProductImageHandler) toProductImage(pi *models.ProductImage) *dtos.ProductImage {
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

func (h *ProductImageHandler) toProductImageReq(req *dtos.ProductImageRequest) *models.ProductImageReq {
	if req == nil {
		return nil
	}
	return &models.ProductImageReq{
		Name:     req.Name,
		ImageURL: req.ImageURL,
		AltText:  req.AltText,
	}
}
