package cache

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/ritchieridanko/apotekly/services/auth/internal/constants"
	"github.com/ritchieridanko/apotekly/services/auth/internal/models"
	ct "github.com/ritchieridanko/apotekly/services/shared/constants"
	cc "github.com/ritchieridanko/apotekly/services/shared/infra/cache"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"go.opentelemetry.io/otel/trace"
)

type TokenCache interface {
	SetEmailChange(ctx context.Context, data *models.SetEmailChangeToken) (err *ce.Error)
	UseEmailChange(ctx context.Context, token string) (authID uint64, newEmail string, err *ce.Error)
	SetEmailVerification(ctx context.Context, data *models.SetEmailVerificationToken) (err *ce.Error)
	UseEmailVerification(ctx context.Context, token string) (authID uint64, err *ce.Error)
	SetPasswordReset(ctx context.Context, data *models.SetPasswordResetToken) (err *ce.Error)
	UsePasswordReset(ctx context.Context, token string) (authID uint64, err *ce.Error)
	IsPasswordResetValid(ctx context.Context, token string) (valid bool, err *ce.Error)
}

type tokenCache struct {
	cache  *cc.Cache
	tracer trace.Tracer
}

func NewTokenCache(cc *cc.Cache, t trace.Tracer) TokenCache {
	return &tokenCache{cache: cc, tracer: t}
}

func (c *tokenCache) SetEmailChange(ctx context.Context, data *models.SetEmailChangeToken) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "SetEmailChangeToken", ct.TraceAttrCache)
	defer span.End()

	emch := constants.CachePrefixEmailChange
	emres := constants.CachePrefixEmailReservation
	script := `
		local token = redis.call("GET", KEYS[1])
		if token then
			local email = redis.call("HGET", KEYS[3] .. ":" .. token, "ne")
			if email then
				redis.call("DEL", KEYS[5] .. ":" .. email)
			end

			redis.call("DEL", KEYS[1])
			redis.call("DEL", KEYS[3] .. ":" .. token)
		end

		local reserved = redis.call("SET", KEYS[4], ARGV[2], "NX", "EX", ARGV[4])
		if not reserved then
			return 0
		end

		redis.call("SET", KEYS[1], ARGV[1], "EX", ARGV[4])
		redis.call("HSET", KEYS[2], "id", ARGV[2], "ne", ARGV[3])
		redis.call("EXPIRE", KEYS[2], ARGV[4])
		return 1
	`

	res, err := c.cache.Evaluate(
		ctx, "s:stemch", script,
		[]string{
			emch + ":" + strconv.FormatUint(data.AuthID, 10), // KEYS[1]
			emch + ":" + data.Token,                          // KEYS[2]
			emch,                                             // KEYS[3]
			emres + ":" + data.NewEmail,                      // KEYS[4]
			emres,                                            // KEYS[5]
		},
		[]any{
			data.Token,                   // ARGV[1]
			data.AuthID,                  // ARGV[2]
			data.NewEmail,                // ARGV[3]
			int(data.Duration.Seconds()), // ARGV[4]
		},
	)
	if err != nil {
		return ce.NewError(
			ce.CodeCacheScriptExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to set email change token: %w", err),
		)
	}

	value, ok := res.(int64)
	if !ok {
		return ce.NewError(
			ce.CodeTypeAssertionFailed,
			ce.MsgInternalServer,
			nil,
			logger.NewField("type", fmt.Sprintf("%T", res)),
		)
	}
	if value == 0 {
		return ce.NewError(
			ce.CodeEmailNotAvailable,
			ce.MsgEmailAlreadyRegistered,
			errors.New("email already reserved"),
		)
	}

	return nil
}

func (c *tokenCache) UseEmailChange(ctx context.Context, token string) (uint64, string, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "UseEmailChangeToken", ct.TraceAttrCache)
	defer span.End()

	emch := constants.CachePrefixEmailChange
	script := `
		if redis.call("EXISTS", KEYS[1]) == 0 then
			return nil
		end

		local data = redis.call("HMGET", KEYS[1], "id", "ne")
		local authID = data[1]
		local email = data[2]
		
		redis.call("DEL", KEYS[1])
		redis.call("DEL", KEYS[2] .. ":" .. authID)
		
		return {authID, email}
	`

	res, err := c.cache.Evaluate(
		ctx, "s:usemch", script,
		[]string{
			emch + ":" + token, // KEYS[1]
			emch,               // KEYS[2]
		},
		nil,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to use email change token: %w", err)

		if errors.Is(err, ce.ErrCacheNoResult) {
			return 0, "", ce.NewError(
				ce.CodeInvalidToken,
				ce.MsgInvalidToken,
				wrappedErr,
			)
		}
		return 0, "", ce.NewError(
			ce.CodeCacheScriptExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	values, ok := res.([]any)
	if !ok || len(values) != 2 {
		return 0, "", ce.NewError(
			ce.CodeTypeAssertionFailed,
			ce.MsgInternalServer,
			nil,
			logger.NewField("type", fmt.Sprintf("%T", res)),
			logger.NewField("length", len(values)),
		)
	}

	id, ok1 := values[0].(string)
	newEmail, ok2 := values[1].(string)
	if !ok1 || !ok2 {
		return 0, "", ce.NewError(
			ce.CodeTypeAssertionFailed,
			ce.MsgInternalServer,
			nil,
			logger.NewField("type_value_1", fmt.Sprintf("%T", values[0])),
			logger.NewField("type_value_2", fmt.Sprintf("%T", values[1])),
		)
	}

	authID, err := utils.ToUint64(id)
	if err != nil {
		return 0, "", ce.NewError(
			ce.CodeTypeConversionFailed,
			ce.MsgInternalServer,
			fmt.Errorf("failed to use email change token: %w", err),
		)
	}

	return authID, newEmail, nil
}

func (c *tokenCache) SetEmailVerification(ctx context.Context, data *models.SetEmailVerificationToken) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "SetEmailVerificationToken", ct.TraceAttrCache)
	defer span.End()

	emver := constants.CachePrefixEmailVerification
	script := `
		local token = redis.call("GET", KEYS[1])
		if token then
			redis.call("DEL", KEYS[1])
			redis.call("DEL", KEYS[3] .. ":" .. token)
		end

		redis.call("SET", KEYS[1], ARGV[1], "EX", ARGV[3])
		redis.call("SET", KEYS[2], ARGV[2], "EX", ARGV[3])
		return 1
	`

	_, err := c.cache.Evaluate(
		ctx, "s:stemver", script,
		[]string{
			emver + ":" + strconv.FormatUint(data.AuthID, 10), // KEYS[1]
			emver + ":" + data.Token,                          // KEYS[2]
			emver,                                             // KEYS[3]
		},
		[]any{
			data.Token,                   // ARGV[1]
			data.AuthID,                  // ARGV[2]
			int(data.Duration.Seconds()), // ARGV[3]
		},
	)
	if err != nil {
		return ce.NewError(
			ce.CodeCacheScriptExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to set email verification token: %w", err),
		)
	}

	return nil
}

func (c *tokenCache) UseEmailVerification(ctx context.Context, token string) (uint64, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "UseEmailVerificationToken", ct.TraceAttrCache)
	defer span.End()

	emver := constants.CachePrefixEmailVerification
	script := `
		local authID = redis.call("GET", KEYS[1])
		if authID then
			redis.call("DEL", KEYS[1])
			redis.call("DEL", KEYS[2] .. ":" .. authID)
			return authID
		end
		return nil
	`

	res, err := c.cache.Evaluate(
		ctx, "s:usemver", script,
		[]string{
			emver + ":" + token, // KEYS[1]
			emver,               // KEYS[2]
		},
		nil,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to use email verification token: %w", err)

		if errors.Is(err, ce.ErrCacheNoResult) {
			return 0, ce.NewError(
				ce.CodeInvalidToken,
				ce.MsgInvalidToken,
				wrappedErr,
			)
		}
		return 0, ce.NewError(
			ce.CodeCacheScriptExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	authID, err := utils.ToUint64(res)
	if err != nil {
		return 0, ce.NewError(
			ce.CodeTypeConversionFailed,
			ce.MsgInternalServer,
			fmt.Errorf("failed to use email verification token: %w", err),
		)
	}

	return authID, nil
}

func (c *tokenCache) SetPasswordReset(ctx context.Context, data *models.SetPasswordResetToken) *ce.Error {
	ctx, span := c.tracer.Start(ctx, "SetPasswordResetToken", ct.TraceAttrCache)
	defer span.End()

	pares := constants.CachePrefixPasswordReset
	script := `
		local token = redis.call("GET", KEYS[1])
		if token then
			redis.call("DEL", KEYS[1])
			redis.call("DEL", KEYS[3] .. ":" .. token)
		end

		redis.call("SET", KEYS[1], ARGV[1], "EX", ARGV[3])
		redis.call("SET", KEYS[2], ARGV[2], "EX", ARGV[3])
		return 1
	`

	_, err := c.cache.Evaluate(
		ctx, "s:stpares", script,
		[]string{
			pares + ":" + strconv.FormatUint(data.AuthID, 10), // KEYS[1]
			pares + ":" + data.Token,                          // KEYS[2]
			pares,                                             // KEYS[3]
		},
		[]any{
			data.Token,                   // ARGV[1]
			data.AuthID,                  // ARGV[2]
			int(data.Duration.Seconds()), // ARGV[3]
		},
	)
	if err != nil {
		return ce.NewError(
			ce.CodeCacheScriptExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to set password reset token: %w", err),
		)
	}

	return nil
}

func (c *tokenCache) UsePasswordReset(ctx context.Context, token string) (uint64, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "UsePasswordResetToken", ct.TraceAttrCache)
	defer span.End()

	pares := constants.CachePrefixPasswordReset
	script := `
		local authID = redis.call("GET", KEYS[1])
		if authID then
			redis.call("DEL", KEYS[1])
			redis.call("DEL", KEYS[2] .. ":" .. authID)
			return authID
		end
		return nil
	`

	res, err := c.cache.Evaluate(
		ctx, "s:uspares", script,
		[]string{
			pares + ":" + token, // KEYS[1]
			pares,               // KEYS[2]
		},
		nil,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to use password reset token: %w", err)

		if errors.Is(err, ce.ErrCacheNoResult) {
			return 0, ce.NewError(
				ce.CodeInvalidToken,
				ce.MsgInvalidToken,
				wrappedErr,
			)
		}
		return 0, ce.NewError(
			ce.CodeCacheScriptExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	authID, err := utils.ToUint64(res)
	if err != nil {
		return 0, ce.NewError(
			ce.CodeTypeConversionFailed,
			ce.MsgInternalServer,
			fmt.Errorf("failed to use password reset token: %w", err),
		)
	}

	return authID, nil
}

func (c *tokenCache) IsPasswordResetValid(ctx context.Context, token string) (bool, *ce.Error) {
	ctx, span := c.tracer.Start(ctx, "CheckIsPasswordResetTokenValid", ct.TraceAttrCache)
	defer span.End()

	exists, err := c.cache.Exists(
		ctx,
		constants.CachePrefixPasswordReset+":"+token,
	)
	if err != nil {
		return false, ce.NewError(
			ce.CodeCacheCommandExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to check if password reset token is valid: %w", err),
		)
	}
	return exists, nil
}
