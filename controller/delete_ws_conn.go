package controller

import (
	"github.com/labstack/echo/v4"
	"mockServer/handle_func"
)

type DeleteConnRequest struct {
	RemoteAddress string `json:"remote_address"`
}

func DeleteWsConnRequest(c echo.Context) error {
	rb := new(DeleteConnRequest)
	err := c.Bind(rb)
	if err != nil {
		return err
	}
	handle_func.CloseConn(rb.RemoteAddress)
	return c.JSON(200, "{'result':200}")
}
