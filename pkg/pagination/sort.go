package pagination

import (
	"strings"
)

type SortDirection string

const (
	SortAsc  SortDirection = "asc"
	SortDesc SortDirection = "desc"
)

type Sort struct {
	Field     string
	Direction SortDirection
}

func ParseSort(raw string, allowed map[string]string, fallback Sort) (Sort, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	parts := strings.Split(raw, ";")
	first := strings.TrimSpace(parts[0])
	if first == "" {
		return fallback, nil
	}
	tokens := strings.Split(first, ",")
	field := strings.TrimSpace(tokens[0])
	mapped, ok := allowed[field]
	if !ok {
		return Sort{}, ErrInvalidSortField
	}
	direction := SortAsc
	if len(tokens) > 1 {
		switch strings.ToLower(strings.TrimSpace(tokens[1])) {
		case string(SortAsc):
			direction = SortAsc
		case string(SortDesc):
			direction = SortDesc
		default:
			return Sort{}, ErrInvalidSortDirection
		}
	}
	return Sort{Field: mapped, Direction: direction}, nil
}

func (s Sort) IsDescending() bool {
	return s.Direction == SortDesc
}

func (s Sort) Value() int {
	if s.Direction == SortDesc {
		return -1
	}
	return 1
}
