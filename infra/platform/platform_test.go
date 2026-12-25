package platform

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/hrvanovicm/bajkom/shared"
)

func TestNewServerHealthAndContext(t *testing.T) {
	metrics := NewMetrics(true)
	var captured *echo.Context
	factory := func(c echo.Context) any {
		captured = &c
		return map[string]string{"hello": "world"}
	}
	e := NewServer(nil, nil, metrics, factory)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if captured == nil {
		t.Fatal("expected context factory to be called")
	}
	if _, ok := shared.FromContext[map[string]string](*captured); !ok {
		t.Fatal("expected factory value stored under AppContextKey")
	}
}

func TestHTTPErrorHandlerAPError(t *testing.T) {
	e := echo.New()
	e.HTTPErrorHandler = HTTPErrorHandler()
	e.Use(CorrelationIDMiddleware())
	e.GET("/boom", func(c echo.Context) error {
		return shared.NotFound("nope")
	})
	req := httptest.NewRequest(http.MethodGet, "/boom", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	if rec.Header().Get(echo.HeaderXCorrelationID) == "" {
		t.Fatal("expected correlation id header")
	}
}
