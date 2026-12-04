package handler

import (
	"POJ-backend-test/internal/todo/controller"
	"POJ-backend-test/internal/todo/repository"
	"POJ-backend-test/internal/todo/service"
	"POJ-backend-test/middleware"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type handlerTodo struct {
	Controller controller.Controller
}

func NewTodoHandler(db *gorm.DB) *handlerTodo {
	r := repository.NewRepository()
	s := service.NewService(db, r)

	return &handlerTodo{
		Controller: controller.NewController(s),
	}
}

func (h *handlerTodo) Route(g *echo.Group) {
	g.Use(middleware.Auth)
	g.GET("", h.Controller.GetAll)
	g.GET("/:id", h.Controller.GetByID)
	g.POST("", h.Controller.Create)
	g.PUT("/:id", h.Controller.Update)
	g.DELETE("/:id", h.Controller.Delete)
}
