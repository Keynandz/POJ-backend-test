package handler

import (
	"POJ-backend-test/internal/auth/controller"
	"POJ-backend-test/internal/auth/repository"
	"POJ-backend-test/internal/auth/service"
	"POJ-backend-test/middleware"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type handlerAuth struct {
	Controller controller.Controller
}

func NewAuthHandler(db *gorm.DB) *handlerAuth {
	r := repository.NewRepository()
	s := service.NewService(db, r)

	return &handlerAuth{
		Controller: controller.NewController(s),
	}
}

func (h *handlerAuth) Route(e *echo.Echo) {
	e.POST("/register", h.Controller.Register)
	e.POST("/login", h.Controller.Login, middleware.LoginRateLimiter())
	e.GET("/me", h.Controller.Me, middleware.Auth)
}
