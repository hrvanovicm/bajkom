package shared

import (
	"errors"
	"net/http"
	"testing"
)

func TestConstructorsStatusAndCode(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   ErrorCode
	}{
		{NotFound("x"), http.StatusNotFound, CodeNotFound},
		{Validation("x"), http.StatusUnprocessableEntity, CodeValidation},
		{MalformedRequest("x"), http.StatusBadRequest, CodeMalformedRequest},
		{Conflict("x"), http.StatusConflict, CodeConflict},
		{ConcurrentModification("x"), http.StatusConflict, CodeConcurrentModification},
		{Internal("x"), http.StatusInternalServerError, CodeInternal},
		{SearchInvalid("x"), http.StatusBadRequest, CodeSearchInvalid},
		{Unauthorized("x"), http.StatusUnauthorized, CodeUnauthorized},
		{Forbidden("x"), http.StatusForbidden, CodeForbidden},
	}
	for _, tc := range cases {
		var apiErr *APIError
		if !errors.As(tc.err, &apiErr) {
			t.Fatalf("expected APIError for %v", tc.err)
		}
		if apiErr.Status != tc.status || apiErr.Code != tc.code {
			t.Fatalf("unexpected error mapping: %+v", apiErr)
		}
	}
}

func TestValidationFailed(t *testing.T) {
	err := ValidationFailed("bad", []FieldError{{Field: "title", Message: "is required"}})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatal("expected APIError")
	}
	if len(apiErr.FieldErrors) != 1 || apiErr.FieldErrors[0].Field != "title" {
		t.Fatalf("unexpected field errors: %+v", apiErr.FieldErrors)
	}
}

func TestWithCorrelationIDClones(t *testing.T) {
	original := NotFound("missing")
	var apiErr *APIError
	if !errors.As(original, &apiErr) {
		t.Fatal("expected APIError")
	}
	cloned := apiErr.WithCorrelationID("abc-123")
	if cloned.CorrelationID != "abc-123" {
		t.Fatalf("expected correlation id, got %q", cloned.CorrelationID)
	}
	if apiErr.CorrelationID != "" {
		t.Fatal("original must not be mutated")
	}
}

func TestClaimsHasPermission(t *testing.T) {
	admin := &Claims{RealmRoles: []Role{RoleAdmin}}
	if !admin.HasPermission(PermEventsCreate) {
		t.Fatal("admin should have every permission")
	}
	user := &Claims{Permissions: []Permission{PermEventsRead}}
	if !user.HasPermission(PermEventsRead) {
		t.Fatal("expected granted permission")
	}
	if user.HasPermission(PermEventsCreate) {
		t.Fatal("unexpected permission")
	}
	var nilClaims *Claims
	if nilClaims.HasPermission(PermEventsRead) {
		t.Fatal("nil claims must not grant permissions")
	}
}
