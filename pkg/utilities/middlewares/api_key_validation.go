package middlewares

import (
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func APIKeyMiddleware(apiKey string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Skip API key validation for Swagger routes
			if strings.HasPrefix(c.Path(), "/swagger/") {
				return next(c)
			}

			// Apply KeyAuth middleware for other routes
			return middleware.KeyAuthWithConfig(middleware.KeyAuthConfig{
				KeyLookup: "header:X-API-Key",
				Validator: func(key string, c echo.Context) (bool, error) {
					return key == apiKey, nil
				},
			})(next)(c)
		}
	}
}
