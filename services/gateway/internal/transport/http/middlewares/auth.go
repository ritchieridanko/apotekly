package middlewares

import (
	"context"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/jwt"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
)

const (
	authHeader string = "Authorization"
	authType   string = "bearer"
)

func Auth(j *jwt.JWT, optional bool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authorization := strings.TrimSpace(ctx.GetHeader(authHeader))
		if len(authorization) == 0 {
			if optional {
				ctx.Next()
				return
			}

			ce.NewError(
				ce.CodeUnauthenticated,
				ce.MsgUnauthenticated,
				errors.New("access token missing from request header"),
			).Bind(
				ctx,
			)

			ctx.Abort()
			return
		}

		auth := strings.Split(authorization, " ")
		if len(auth) != 2 || strings.ToLower(auth[0]) != authType {
			if optional {
				ctx.Next()
				return
			}

			ce.NewError(
				ce.CodeUnauthenticated,
				ce.MsgUnauthenticated,
				errors.New("access token is malformed"),
				logger.NewField("access_token", authorization),
			).Bind(
				ctx,
			)

			ctx.Abort()
			return
		}

		claim, err := j.Parse(auth[1])
		if err != nil {
			if optional {
				ctx.Next()
				return
			}

			switch {
			case
				errors.Is(err, ce.ErrInvalidJWTClaim),
				errors.Is(err, ce.ErrJWTExpired),
				errors.Is(err, ce.ErrJWTMalformed):
				ce.NewError(
					ce.CodeUnauthenticated,
					ce.MsgUnauthenticated,
					err,
				).Bind(
					ctx,
				)
			default:
				ce.NewError(
					ce.CodeUnknown,
					ce.MsgInternalServer,
					err,
				).Bind(
					ctx,
				)
			}

			ctx.Abort()
			return
		}

		var pharmacyID *uuid.UUID
		if claim.Role == constants.RolePharmacy && claim.PharmacyID != nil {
			id := utils.ToUUID(*claim.PharmacyID)
			pharmacyID = &id
		}

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(),
				constants.CtxKeyAuth,
				&utils.AuthContext{
					AuthID:          claim.AuthID,
					Role:            claim.Role,
					IsEmailVerified: claim.IsEmailVerified,
					PharmacyID:      pharmacyID,
				},
			),
		)

		ctx.Next()
	}
}
