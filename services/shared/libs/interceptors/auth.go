package interceptors

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/google/uuid"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/authorizer"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func Auth(a map[string]*authorizer.Authorizer, l *logger.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		// Check if method requires authorization
		authz, required := a[info.FullMethod]
		if !required {
			return handler(ctx, req)
		}
		if authz == nil {
			return nil, ce.NewError(
				ce.CodeAuthorizerNotInitialized,
				ce.MsgInternalServer,
				errors.New("authorizer is nil"),
			)
		}

		// Check if metadata exists
		md, exists := metadata.FromIncomingContext(ctx)
		if !exists {
			return nil, ce.NewError(ce.CodeMissingMetadata, ce.MsgInternalServer, nil)
		}

		// Check if authentication is optional
		var authID uint64
		if authz.IsAuthOptional() {
			values := md.Get(constants.MDKeyAuthID)
			if len(values) == 0 {
				return handler(ctx, req)
			}

			id, err := strconv.ParseUint(values[0], 10, 64)
			if err != nil {
				l.Warn(
					ctx,
					"auth_id provided. failed to convert to uint64",
					logger.NewField("auth_id", values[0]),
					logger.NewField("error_code", ce.CodeTypeConversionFailed),
					logger.NewField("error", err),
				)

				return handler(ctx, req)
			}

			authID = id
		}

		// Check if authentication is required
		if authz.IsAuthRequired() {
			values := md.Get(constants.MDKeyAuthID)
			if len(values) == 0 {
				return nil, ce.NewError(
					ce.CodeUnauthenticated,
					ce.MsgUnauthenticated,
					errors.New("auth_id missing from metadata"),
				)
			}

			id, err := strconv.ParseUint(values[0], 10, 64)
			if err != nil {
				return nil, ce.NewError(
					ce.CodeTypeConversionFailed,
					ce.MsgInternalServer,
					fmt.Errorf("failed to convert auth_id (%v) to uint64: %w", values[0], err),
				)
			}

			authID = id
		}

		// Check if email verification is required
		var isEmailVerified bool
		if authz.IsEmailVerificationRequired() {
			values := md.Get(constants.MDKeyIsVerified)
			if len(values) == 0 {
				return nil, ce.NewError(
					ce.CodeEmailNotVerified,
					ce.MsgEmailNotVerified,
					errors.New("is_email_verified missing from metadata"),
				)
			}

			verified, err := strconv.ParseBool(values[0])
			if err != nil {
				return nil, ce.NewError(
					ce.CodeTypeConversionFailed,
					ce.MsgInternalServer,
					fmt.Errorf("failed to convert is_email_verified (%v) to bool: %w", values[0], err),
				)
			}
			if !verified {
				return nil, ce.NewError(ce.CodeEmailNotVerified, ce.MsgEmailNotVerified, nil)
			}

			isEmailVerified = verified
		}

		// Check if role authorization is required
		var role constants.Role
		var pharmacyID *uuid.UUID
		if authz.IsRoleRequired() {
			values := md.Get(constants.MDKeyRole)
			if len(values) == 0 {
				return nil, ce.NewError(
					ce.CodeRoleNotAuthorized,
					ce.MsgUnauthorized,
					errors.New("role missing from metadata"),
				)
			}
			if role = constants.Role(values[0]); !authz.IsRoleAuthorized(role) {
				return nil, ce.NewError(
					ce.CodeRoleNotAuthorized,
					ce.MsgUnauthorized,
					errors.New("role unauthorized"),
					logger.NewField("role", role),
				)
			}
			if role == constants.RolePharmacy {
				values := md.Get(constants.MDKeyPharmacyID)
				if len(values) > 0 {
					id := utils.ToUUID(values[0])
					pharmacyID = &id
				}
			}
		}

		return handler(
			context.WithValue(
				ctx,
				constants.CtxKeyAuth,
				&utils.AuthContext{
					AuthID:          authID,
					Role:            role,
					IsEmailVerified: isEmailVerified,
					PharmacyID:      pharmacyID,
				},
			),
			req,
		)
	}
}
