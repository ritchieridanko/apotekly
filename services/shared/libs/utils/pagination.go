package utils

import (
	"encoding/base64"
	"encoding/json"
)

type OffsetPagination struct {
	Page int
	Size int
}

func (p *OffsetPagination) Offset() int {
	return (p.Page - 1) * p.Size
}

func EncodeCursor(value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func DecodeCursor[T any](cursor string) (*T, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, err
	}

	var Pagination T
	if err := json.Unmarshal(raw, &Pagination); err != nil {
		return nil, err
	}
	return &Pagination, nil
}
