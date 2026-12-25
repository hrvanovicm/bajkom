package platform

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/hrvanovicm/bajkom/infra/config"
	"github.com/hrvanovicm/bajkom/shared"
)

type ContextFactory func(c echo.Context) any

func NewServer(cfg *config.Config, log *slog.Logger, metrics *Metrics, factory ContextFactory) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HTTPErrorHandler = HTTPErrorHandler()
	e.Validator = NewValidator()

	if cfg != nil {
		e.Use(middleware.Recover())
		origins := cfg.CORS.AllowedOrigins
		if len(origins) == 0 {
			origins = []string{"*"}
		}
		e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins: origins,
			AllowMethods: []string{
				http.MethodGet,
				http.MethodPost,
				http.MethodPut,
				http.MethodPatch,
				http.MethodDelete,
				http.MethodOptions,
			},
			AllowHeaders: []string{
				echo.HeaderOrigin,
				echo.HeaderContentType,
				echo.HeaderAccept,
				echo.HeaderAuthorization,
				echo.HeaderXCorrelationID,
				echo.HeaderXRequestID,
			},
		}))
	}

	e.Use(requestLogging(log))
	e.Use(CorrelationIDMiddleware())
	if metrics != nil {
		e.Use(metrics.Middleware())
	}
	if factory != nil {
		e.Use(ContextMiddleware(factory))
	}

	e.GET("/healthz", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	if cfg != nil && cfg.Observability.MetricsEnabled && metrics != nil {
		path := cfg.Observability.MetricsPath
		if path == "" {
			path = "/metrics"
		}
		handler := echo.WrapHandler(metrics.Handler())
		e.GET(path, handler)
	}

	return e
}

func requestLogging(log *slog.Logger) echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod:  true,
		LogURI:     true,
		LogStatus:  true,
		LogLatency: true,
		LogError:   true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			if log == nil {
				return nil
			}
			attrs := []any{
				slog.String("method", v.Method),
				slog.String("uri", v.URI),
				slog.Int("status", v.Status),
				slog.Duration("latency", v.Latency),
			}
			if v.Error != nil {
				log.Error("http request failed", append(attrs, slog.String("error", v.Error.Error()))...)
				return nil
			}
			log.Info("http request", attrs...)
			return nil
		},
	})
}

type Validator struct {
	validate *validator.Validate
}

var (
	sharedValidatorMu sync.RWMutex
	sharedValidator   *Validator
)

func NewValidator() *Validator {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" || name == "" {
			return fld.Name
		}
		return name
	})
	val := &Validator{validate: v}
	sharedValidatorMu.Lock()
	sharedValidator = val
	sharedValidatorMu.Unlock()
	return val
}

func (v *Validator) Validate(i any) error {
	if v == nil || v.validate == nil {
		return nil
	}
	if err := v.validate.Struct(i); err != nil {
		return toAPIError(err)
	}
	return nil
}

func (v *Validator) RegisterValidation(tag string, fn validator.Func) error {
	if v == nil || v.validate == nil {
		return fmt.Errorf("validator is not initialized")
	}
	return v.validate.RegisterValidation(tag, fn)
}

func RegisterValidation(tag string, fn validator.Func) error {
	sharedValidatorMu.RLock()
	val := sharedValidator
	sharedValidatorMu.RUnlock()
	if val == nil {
		return fmt.Errorf("shared validator is not initialized")
	}
	return val.RegisterValidation(tag, fn)
}

func toAPIError(err error) error {
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return shared.Validation(err.Error())
	}
	fields := make([]shared.FieldError, 0, len(validationErrors))
	for _, fe := range validationErrors {
		fields = append(fields, shared.FieldError{
			Field:   fe.Field(),
			Message: validationMessage(fe),
		})
	}
	return shared.ValidationFailed("request validation failed", fields)
}

func validationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email address"
	case "url", "http_url":
		return "must be a valid URL"
	case "min":
		return fmt.Sprintf("must be at least %s characters", fe.Param())
	case "max":
		return fmt.Sprintf("must be at most %s characters", fe.Param())
	case "oneof":
		return fmt.Sprintf("must be one of [%s]", fe.Param())
	default:
		return fmt.Sprintf("failed %s validation", fe.Tag())
	}
}

var _ echo.Validator = (*Validator)(nil)
