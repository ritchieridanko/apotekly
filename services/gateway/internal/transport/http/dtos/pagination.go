package dtos

type CursorPaginationParams struct {
	Cursor *string `form:"cursor"`
	Limit  int     `form:"limit"`
}

type OffsetPaginationParams struct {
	Page int `form:"page,default=1"`
	Size int `form:"size,default=10"`
}
