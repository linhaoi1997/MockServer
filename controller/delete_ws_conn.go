package controller

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"mockServer/db"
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

func GetWsConnections(c echo.Context) error {
	results := handle_func.ManageWsMap.AllConnections()
	fmt.Println(results)
	//result, err := json.Marshal(results)
	//if err != nil {
	//	return err
	//}
	return c.JSON(200, results)
}

func DeleteWsMock(c echo.Context) error {
	rb := new(DeleteConnRequest)
	err := c.Bind(rb)
	if err != nil {
		return err
	}
	handle_func.WsMockConfig[*rb.RemoteAddress] = make([]db.MockWsParams, 0)
	return c.JSON(200, "{'result':200}")
}
