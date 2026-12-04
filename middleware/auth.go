package middleware

import (
	"strings"

	"POJ-backend-test/pkg/constant"
	res "POJ-backend-test/pkg/util/response"
	"POJ-backend-test/pkg/util/token"

	"github.com/labstack/echo/v4"
)

func Auth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		header := c.Request().Header.Get(echo.HeaderAuthorization)
		if !strings.HasPrefix(header, "Bearer ") {
			return res.ErrorResponse(c, res.Unauthorized("Token tidak ditemukan, silakan login"))
		}

		claims, err := token.Parse(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			return res.ErrorResponse(c, res.Unauthorized("Token tidak valid atau sudah kadaluarsa"))
		}

		c.Set(constant.CTX_USER_ID, claims.UserID)
		return next(c)
	}
}

func GetUserID(c echo.Context) uint {
	id, _ := c.Get(constant.CTX_USER_ID).(uint)
	return id
}
