package dto

import (
	"net/http"

	"github.com/wb-go/wbf/ginext"
)

type Success struct {
	Result interface{} `json:"result"`
}

type Error struct {
	Message string `json:"error"`
}

func JSON(c *ginext.Context, status int, data interface{}) {
	c.JSON(status, data)
}

func OK(c *ginext.Context, result interface{}) {
	JSON(c, http.StatusOK, Success{Result: result})
}

func Internal(c *ginext.Context, err error) {
	JSON(c, http.StatusInternalServerError, Error{Message: err.Error()})
}

func BadRequest(c *ginext.Context, err error) {
	JSON(c, http.StatusBadRequest, Error{Message: err.Error()})
}

func Forbidden(c *ginext.Context, err error) {
	c.JSON(http.StatusForbidden, ginext.H{
		"error": err.Error(),
	})
}

func Created(c *ginext.Context, data interface{}) {
	c.JSON(http.StatusCreated, data)
}

func Unauthorized(c *ginext.Context, err error) {
	c.JSON(http.StatusUnauthorized, ginext.H{
		"error": err.Error(),
	})
}

func NotFound(c *ginext.Context, err error) {
	c.JSON(http.StatusNotFound, ginext.H{
		"error": err.Error(),
	})
}
