package routes

import (
	"POJ-backend-test/pkg/constant"
	"POJ-backend-test/pkg/db"
	"POJ-backend-test/routes/handler"
	"POJ-backend-test/web"

	"github.com/labstack/echo/v4"
)

func Init(e *echo.Echo) {
	conn, err := db.GetConnection(constant.DB_POJ)
	if err != nil {
		panic("Failed init db, connection is undefined")
	}

	e.StaticFS("/", web.Files())

	handler.NewAuthHandler(conn).Route(e)
	handler.NewTodoHandler(conn).Route(e.Group("/todos"))
}
