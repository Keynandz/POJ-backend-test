package controller

import (
	"net/http"
	"strconv"

	"POJ-backend-test/internal/todo/service"
	"POJ-backend-test/middleware"
	"POJ-backend-test/model/base"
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

func (co *controllerImpl) GetAll(c echo.Context) error {
	var query base.PaginationQuery
	if err := (&echo.DefaultBinder{}).BindQueryParams(c, &query); err != nil {
		return res.ErrorResponse(c, res.BadRequest("Query parameter tidak valid"))
	}
	if err := c.Validate(&query); err != nil {
		return res.ErrorResponse(c, res.BadRequest(err.Error()))
	}

	result, info, err := co.Service.GetAll(c.Request().Context(), middleware.GetUserID(c), query)
	if err != nil {
		return res.ErrorResponse(c, err)
	}
	return res.SuccessWithInfo(c, http.StatusOK, "Berhasil mengambil data todo", result, info)
}

func (co *controllerImpl) GetByID(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return res.ErrorResponse(c, err)
	}

	result, err := co.Service.GetByID(c.Request().Context(), middleware.GetUserID(c), id)
	if err != nil {
		return res.ErrorResponse(c, err)
	}
	return res.Success(c, http.StatusOK, "Berhasil mengambil detail todo", result)
}

func (co *controllerImpl) Create(c echo.Context) error {
	req, err := bindTodo(c)
	if err != nil {
		return res.ErrorResponse(c, err)
	}

	result, err := co.Service.Create(c.Request().Context(), middleware.GetUserID(c), *req)
	if err != nil {
		return res.ErrorResponse(c, err)
	}
	return res.Success(c, http.StatusCreated, "Todo berhasil ditambahkan", result)
}

func (co *controllerImpl) Update(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return res.ErrorResponse(c, err)
	}

	req, err := bindTodo(c)
	if err != nil {
		return res.ErrorResponse(c, err)
	}

	result, err := co.Service.Update(c.Request().Context(), middleware.GetUserID(c), id, *req)
	if err != nil {
		return res.ErrorResponse(c, err)
	}
	return res.Success(c, http.StatusOK, "Todo berhasil diupdate", result)
}

func (co *controllerImpl) Delete(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return res.ErrorResponse(c, err)
	}

	if err := co.Service.Delete(c.Request().Context(), middleware.GetUserID(c), id); err != nil {
		return res.ErrorResponse(c, err)
	}
	return res.Success(c, http.StatusOK, "Todo berhasil dihapus", nil)
}

func bindTodo(c echo.Context) (*dto.TodoRequest, error) {
	var req dto.TodoRequest
	if err := (&echo.DefaultBinder{}).BindBody(c, &req); err != nil {
		return nil, res.BadRequest("Format request tidak valid")
	}
	if err := c.Validate(&req); err != nil {
		return nil, res.BadRequest(err.Error())
	}
	return &req, nil
}

func parseID(c echo.Context) (uint, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, res.BadRequest("ID tidak valid")
	}
	return uint(id), nil
}
