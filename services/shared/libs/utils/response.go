package utils

import (
	"time"

	"github.com/gin-gonic/gin"
)

type (
	httpResponse[T any] struct {
		Status     int         `json:"status"`
		Message    string      `json:"message"`
		Data       T           `json:"data"`
		Metadata   metadata    `json:"metadata"`
		Pagination *Pagination `json:"pagination,omitempty"`
	}

	metadata struct {
		RequestID string    `json:"request_id"`
		Timestamp time.Time `json:"timestamp"`
	}

	Pagination struct {
		// Offset-Based
		Page  *int   `json:"page,omitempty"`
		Size  *int   `json:"size,omitempty"`
		Total *int64 `json:"total,omitempty"`

		// Cursor-Based
		NextCursor *string `json:"next_cursor,omitempty"`
		HasMore    *bool   `json:"has_more,omitempty"`
	}
)

func SetHTTPResponse[T any](ctx *gin.Context, status int, message string, data T, p *Pagination) {
	ctx.JSON(
		status,
		httpResponse[T]{
			Status:  status,
			Message: message,
			Data:    data,
			Metadata: metadata{
				RequestID: CtxRequestID(ctx.Request.Context()),
				Timestamp: time.Now().UTC(),
			},
			Pagination: p,
		},
	)
}
