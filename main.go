package main

import (
	"net/http"
	"os"

	"POJ-backend-test/pkg/db"
	"POJ-backend-test/pkg/migration"
	"POJ-backend-test/pkg/util"
	"POJ-backend-test/pkg/util/env"
	"POJ-backend-test/routes"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/sirupsen/logrus"
)

func main() {
	e := echo.New()

	env.Load()

	db.Init()

	migration.Init()

	e.Validator = util.NewValidator()
	logrus.SetOutput(os.Stdout)

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPut, http.MethodPost, http.MethodDelete},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	routes.Init(e)

	port := env.GetString("PORT")
	if port == "" {
		port = "9090"
	}
	e.Logger.Fatal(e.Start(":" + port))
}
