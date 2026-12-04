package response

import (
	"net/http"

	"POJ-backend-test/model/base"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

type Meta struct {
	Success bool                 `json:"success"`
	Message string               `json:"message"`
	Info    *base.PaginationInfo `json:"info,omitempty"`
}

type successResponse struct {
	Meta Meta        `json:"meta"`
	Data interface{} `json:"data"`
}

type errorResponse struct {
	Meta  Meta   `json:"meta"`
	Error string `json:"error"`
}

type Error struct {
	Code    int
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

func NewError(code int, message string) *Error {
	return &Error{Code: code, Message: message}
}

func BadRequest(message string) *Error {
	return NewError(http.StatusBadRequest, message)
}

func Unauthorized(message string) *Error {
	return NewError(http.StatusUnauthorized, message)
}

func NotFound(message string) *Error {
	return NewError(http.StatusNotFound, message)
}

func Conflict(message string) *Error {
	return NewError(http.StatusConflict, message)
}

func TooManyRequests(message string) *Error {
	return NewError(http.StatusTooManyRequests, message)
}

func Success(c echo.Context, code int, message string, data interface{}) error {
	return SuccessWithInfo(c, code, message, data, nil)
}

func SuccessWithInfo(c echo.Context, code int, message string, data interface{}, info *base.PaginationInfo) error {
	return c.JSON(code, successResponse{
		Meta: Meta{Success: true, Message: message, Info: info},
		Data: data,
	})
}

func ErrorResponse(c echo.Context, err error) error {
	appErr, ok := err.(*Error)
	if !ok {
		logrus.Error(err)
		appErr = NewError(http.StatusInternalServerError, "Terjadi kesalahan pada server")
	}

	return c.JSON(appErr.Code, errorResponse{
		Meta:  Meta{Success: false, Message: appErr.Message},
		Error: http.StatusText(appErr.Code),
	})
}
