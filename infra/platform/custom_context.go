package platform

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/hrvanovicm/bajkom/infra/config"
	"github.com/hrvanovicm/bajkom/shared"
)

type Context interface {
	echo.Context
	DB() *mongo.Database
	Log() *slog.Logger
	Cfg() *config.Config
	Clock() time.Time
	Metrics() *Metrics
	Claims() *shared.Claims
	RequestID() string
}

type Base struct {
	echo.Context
	db      *mongo.Database
	log     *slog.Logger
	cfg     *config.Config
	clock   func() time.Time
	metrics *Metrics
}

func NewBase(c echo.Context, db *mongo.Database, log *slog.Logger, cfg *config.Config, clock func() time.Time, metrics *Metrics) *Base {
	if clock == nil {
		clock = time.Now
	}
	return &Base{
		Context: c,
		db:      db,
		log:     log,
		cfg:     cfg,
		clock:   clock,
		metrics: metrics,
	}
}

func (b *Base) DB() *mongo.Database {
	if b == nil {
		return nil
	}
	return b.db
}

func (b *Base) Log() *slog.Logger {
	if b == nil || b.log == nil {
		return slog.Default()
	}
	return b.log
}

func (b *Base) Cfg() *config.Config {
	if b == nil {
		return nil
	}
	return b.cfg
}

func (b *Base) Clock() time.Time {
	if b == nil || b.clock == nil {
		return time.Now()
	}
	return b.clock()
}

func (b *Base) Metrics() *Metrics {
	if b == nil {
		return nil
	}
	return b.metrics
}

func (b *Base) Claims() *shared.Claims {
	if b == nil || b.Context == nil {
		return nil
	}
	return Claims(b.Context)
}

func (b *Base) RequestID() string {
	if b == nil || b.Context == nil {
		return ""
	}
	return CorrelationID(b.Context)
}

const (
	claimsKey      = "bajkom.claims"
	correlationKey = "bajkom.correlationId"
)

func SetClaims(c echo.Context, claims *shared.Claims) {
	if c == nil {
		return
	}
	c.Set(claimsKey, claims)
}

func Claims(c echo.Context) *shared.Claims {
	if c == nil {
		return nil
	}
	claims, ok := c.Get(claimsKey).(*shared.Claims)
	if !ok {
		return nil
	}
	return claims
}

func CorrelationID(c echo.Context) string {
	if c == nil {
		return ""
	}
	if v, ok := c.Get(correlationKey).(string); ok {
		return v
	}
	return c.Response().Header().Get(echo.HeaderXCorrelationID)
}

func SetCorrelationID(c echo.Context, id string) {
	if c == nil {
		return
	}
	c.Set(correlationKey, id)
	c.Response().Header().Set(echo.HeaderXCorrelationID, id)
}

func CorrelationIDMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			id := strings.TrimSpace(c.Request().Header.Get(echo.HeaderXCorrelationID))
			if id == "" {
				id = uuid.NewString()
			}
			SetCorrelationID(c, id)
			return next(c)
		}
	}
}

func ContextMiddleware(factory func(c echo.Context) any) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if factory != nil {
				if v := factory(c); v != nil {
					c.Set(shared.AppContextKey, v)
				}
			}
			return next(c)
		}
	}
}

func HTTPErrorHandler() echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}
		correlationID := CorrelationID(c)

		var apiErr *shared.APIError
		if errors.As(err, &apiErr) {
			body := apiErr
			if body.CorrelationID == "" {
				body = apiErr.WithCorrelationID(correlationID)
			}
			_ = c.JSON(body.Status, body)
			return
		}

		var echoErr *echo.HTTPError
		if errors.As(err, &echoErr) {
			message := http.StatusText(echoErr.Code)
			if msg, ok := echoErr.Message.(string); ok && msg != "" {
				message = msg
			}
			code := shared.CodeMalformedRequest
			if echoErr.Code >= http.StatusInternalServerError {
				code = shared.CodeInternal
			}
			body := &shared.APIError{
				Code:          code,
				Message:       message,
				CorrelationID: correlationID,
				Timestamp:     time.Now().UTC(),
				Status:        echoErr.Code,
			}
			_ = c.JSON(echoErr.Code, body)
			return
		}

		body := &shared.APIError{
			Code:          shared.CodeInternal,
			Message:       http.StatusText(http.StatusInternalServerError),
			CorrelationID: correlationID,
			Timestamp:     time.Now().UTC(),
			Status:        http.StatusInternalServerError,
		}
		_ = c.JSON(http.StatusInternalServerError, body)
	}
}
