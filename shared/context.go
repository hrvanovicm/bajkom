package shared

import "github.com/labstack/echo/v4"

const AppContextKey = "bajkom.app"

func FromContext[T any](c echo.Context) (T, bool) {
	var zero T
	if c == nil {
		return zero, false
	}
	v := c.Get(AppContextKey)
	if v == nil {
		return zero, false
	}
	typed, ok := v.(T)
	if !ok {
		return zero, false
	}
	return typed, true
}
