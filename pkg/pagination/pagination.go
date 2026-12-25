package pagination

import (
	"errors"
	"strconv"
	"strings"
)

const (
	DefaultPage = 1
	DefaultSize = 20
	MaxSize     = 100
)

var ErrInvalidPage = errors.New("page must be greater than or equal to 1")
var ErrInvalidSize = errors.New("size must be between 1 and 100")

type Page struct {
	Page int
	Size int
}

func New(page, size int) (Page, error) {
	if page < 1 {
		return Page{}, ErrInvalidPage
	}
	if size < 1 || size > MaxSize {
		return Page{}, ErrInvalidSize
	}
	return Page{Page: page, Size: size}, nil
}

func Default() Page {
	return Page{Page: DefaultPage, Size: DefaultSize}
}

func Parse(pageParam, sizeParam string) (Page, error) {
	page := DefaultPage
	size := DefaultSize
	if strings.TrimSpace(pageParam) != "" {
		parsed, err := strconv.Atoi(strings.TrimSpace(pageParam))
		if err != nil {
			return Page{}, ErrInvalidPage
		}
		page = parsed
	}
	if strings.TrimSpace(sizeParam) != "" {
		parsed, err := strconv.Atoi(strings.TrimSpace(sizeParam))
		if err != nil {
			return Page{}, ErrInvalidSize
		}
		size = parsed
	}
	return New(page, size)
}

func (p Page) Offset() int64 {
	if p.Page < 1 {
		return 0
	}
	return int64((p.Page - 1) * p.Size)
}

func (p Page) Limit() int64 {
	if p.Size < 1 {
		return 0
	}
	return int64(p.Size)
}

func (p Page) Slice[T any](items []T) []T {
	if len(items) == 0 || p.Size < 1 || p.Page < 1 {
		return nil
	}
	start := (p.Page - 1) * p.Size
	if start >= len(items) {
		return nil
	}
	end := start + p.Size
	if end > len(items) {
		end = len(items)
	}
	return items[start:end]
}

type Result[T any] struct {
	Items []T   `json:"items"`
	Page  int   `json:"page"`
	Size  int   `json:"size"`
	Total int64 `json:"total"`
}
