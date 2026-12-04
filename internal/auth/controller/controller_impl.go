package controller

import (
	"net/http"

	"POJ-backend-test/internal/auth/service"
	"POJ-backend-test/middleware"
	"POJ-backend-test/model/dto"
	res "POJ-backend-test/pkg/util/response"

	"github.com/labstack/echo/v4"
)

type controllerImpl struct {
	Service service.Service
}

func NewController(Service service.Service) Controller {
	return &controllerImpl{Service: Service}
}

func (co *controllerImpl) Register(c echo.Context) error {
	var req dto.RegisterRequest
	if err := bindAndValidate(c, &req); err != nil {
		return res.ErrorResponse(c, err)
	}

	result, err := co.Service.Register(c.Request().Context(), req)
	if err != nil {
		return res.ErrorResponse(c, err)
	}

	return res.Success(c, http.StatusCreated, "Register berhasil", result)
}

func (co *controllerImpl) Login(c echo.Context) error {
	var req dto.LoginRequest
	if err := bindAndValidate(c, &req); err != nil {
		return res.ErrorResponse(c, err)
	}

	result, err := co.Service.Login(c.Request().Context(), req)
	if err != nil {
		return res.ErrorResponse(c, err)
	}

	return res.Success(c, http.StatusOK, "Login berhasil", result)
}

func (co *controllerImpl) Me(c echo.Context) error {
	result, err := co.Service.Me(c.Request().Context(), middleware.GetUserID(c))
	if err != nil {
		return res.ErrorResponse(c, err)
	}

	return res.Success(c, http.StatusOK, "Berhasil mengambil profil", result)
}

func bindAndValidate(c echo.Context, req interface{}) error {
	if err := c.Bind(req); err != nil {
		return res.BadRequest("Format request tidak valid")
	}
	if err := c.Validate(req); err != nil {
		return res.BadRequest(err.Error())
	}
	return nil
}
