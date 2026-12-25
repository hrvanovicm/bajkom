package pagination

import (
	"testing"
)

func TestParseDefaults(t *testing.T) {
	p, err := Parse("", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Page != DefaultPage || p.Size != DefaultSize {
		t.Fatalf("expected defaults, got %+v", p)
	}
}

func TestNewRejectsInvalid(t *testing.T) {
	if _, err := New(0, 10); err == nil {
		t.Fatal("expected error for page 0")
	}
	if _, err := New(1, 0); err == nil {
		t.Fatal("expected error for size 0")
	}
	if _, err := New(1, MaxSize+1); err == nil {
		t.Fatal("expected error for oversized page")
	}
}

func TestOffsetAndSlice(t *testing.T) {
	p, err := New(2, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Offset() != 3 || p.Limit() != 3 {
		t.Fatalf("unexpected offset/limit: %d/%d", p.Offset(), p.Limit())
	}
	items := []int{1, 2, 3, 4, 5, 6, 7}
	got := p.Slice(items)
	if len(got) != 3 || got[0] != 4 || got[2] != 6 {
		t.Fatalf("unexpected slice: %v", got)
	}
}

func TestParseSort(t *testing.T) {
	allowed := map[string]string{"createdAt": "createdAt", "title": "title"}
	s, err := ParseSort("createdAt,desc", allowed, Sort{Field: "createdAt", Direction: SortAsc})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Field != "createdAt" || !s.IsDescending() {
		t.Fatalf("unexpected sort: %+v", s)
	}
	if _, err := ParseSort("bogus,asc", allowed, Sort{}); err == nil {
		t.Fatal("expected error for unknown sort field")
	}
	if _, err := ParseSort("title,sideways", allowed, Sort{}); err == nil {
		t.Fatal("expected error for invalid direction")
	}
}
