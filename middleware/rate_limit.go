package middleware

import (
	"time"

	"POJ-backend-test/pkg/constant"
	"POJ-backend-test/pkg/util/env"
	res "POJ-backend-test/pkg/util/response"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"
)

func LoginRateLimiter() echo.MiddlewareFunc {
	perMinute := env.GetInt(constant.LOGIN_RATE_LIMIT_PER_MINUTE)
	if perMinute <= 0 {
		perMinute = 5
	}

	store := echoMiddleware.NewRateLimiterMemoryStoreWithConfig(echoMiddleware.RateLimiterMemoryStoreConfig{
		Rate:      rate.Limit(float64(perMinute) / 60),
		Burst:     perMinute,
		ExpiresIn: 3 * time.Minute,
	})

	return echoMiddleware.RateLimiterWithConfig(echoMiddleware.RateLimiterConfig{
		Store: store,
		IdentifierExtractor: func(c echo.Context) (string, error) {
			return c.RealIP(), nil
		},
		ErrorHandler: func(c echo.Context, err error) error {
			return res.ErrorResponse(c, res.TooManyRequests("Gagal mengidentifikasi request"))
		},
		DenyHandler: func(c echo.Context, identifier string, err error) error {
			return res.ErrorResponse(c, res.TooManyRequests("Terlalu banyak percobaan login, coba lagi nanti"))
		},
	})
}
