package controller

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"mockServer/handle_func"
)

type DeleteConnRequest struct {
	RemoteAddress *string `json:"remote_address"`
	ConnId        string  `json:"conn_id" default:""`
	Msg           string  `json:"msg" default:""`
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
	handle_func.DeleteWsMockConfig(*rb.RemoteAddress)
	return c.JSON(200, "{'result':200}")
}

func SendMsgToWs(c echo.Context) error {
	rb := new(DeleteConnRequest)
	err := c.Bind(rb)
	if err != nil {
		return err
	}
	handle_func.ManageWsMap.SendMsgToChannel(*rb.RemoteAddress, rb.Msg, rb.ConnId)
	return c.JSON(200, "{'result':200}")
}
