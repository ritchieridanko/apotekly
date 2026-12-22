package middlewares

import (
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
)

func Logging(clientAddr string, l *logger.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()
		ctx.Next()
		errs := ctx.Errors

		// Check if Request is OK
		fs := []logger.Field{
			logger.NewField("method", ctx.Request.Method),
			logger.NewField("path", ctx.FullPath()),
			logger.NewField("latency", time.Since(start).String()),
		}
		if len(errs) == 0 {
			fs = append(fs, logger.NewField("status", ctx.Writer.Status()))
			l.Info(ctx.Request.Context(), "REQUEST OK", fs...)
			return
		}

		// Check if Request fails
		var e *ce.Error
		if errors.As(errs[0].Err, &e) {
			status := e.ToHTTPErr()

			fs = append(fs, logger.NewField("status", status))
			fs = append(fs, e.Fields()...)
			fs = append(
				fs,
				logger.NewField("error_code", e.Code()),
				logger.NewField("error", e.Error()),
			)

			if status >= http.StatusInternalServerError {
				l.Error(ctx.Request.Context(), "SYSTEM ERROR", fs...)
			} else {
				l.Warn(ctx.Request.Context(), "REQUEST ERROR", fs...)
			}

			if e.AsQuery() {
				ctx.Redirect(
					http.StatusTemporaryRedirect,
					clientAddr+"/auth/oauth-callback?error="+url.QueryEscape(string(e.Code()))+"&err_desc="+url.QueryEscape(e.Message()),
				)

				return
			}

			utils.SetHTTPResponse[any](ctx, status, e.Message(), nil, nil)
			return
		}

		// Unknown Error Fallback
		fs = append(
			fs,
			logger.NewField("status", http.StatusInternalServerError),
			logger.NewField("error_code", ce.CodeUnknown),
			logger.NewField("error", errs[0].Err.Error()),
		)

		l.Error(ctx.Request.Context(), "UNKNOWN ERROR", fs...)
		utils.SetHTTPResponse[any](ctx, http.StatusInternalServerError, ce.MsgInternalServer, nil, nil)
	}
}
