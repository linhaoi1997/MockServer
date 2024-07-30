package controller

import (
	"github.com/labstack/echo/v4"
	"mockServer/handle_func"
)

type DeleteConnRequest struct {
	RemoteAddress *string `json:"remote_address"`
	ConnId        string  `json:"conn_id" default:""`
}

func DeleteWsConnRequest(c echo.Context) error {
	rb := new(DeleteConnRequest)
	err := c.Bind(rb)
	if err != nil {
		return err
	}
	handle_func.ManageWsMap.CloseConn(*rb.RemoteAddress, rb.ConnId)
	return c.JSON(200, "{'result':200}")
}
