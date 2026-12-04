package controller

import "github.com/labstack/echo/v4"

type Controller interface {
	Register(c echo.Context) error
	Login(c echo.Context) error
	Me(c echo.Context) error
}
