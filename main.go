package main

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	log "github.com/sirupsen/logrus"
	"mockServer/controller"
	"mockServer/handle_func"
	"net/http"
	_ "net/http/pprof" // 导入此包以启用 pprof HTTP 服务
)

func main() {
	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	//if l, ok := e.Logger.(*log.Logger); ok {
	//	l.SetHeader("${time_rfc3339_nano} ${level} ${short_file} ${line}: ")
	//}
	log.SetFormatter(&log.JSONFormatter{})
	//e.Logger.SetLevel(log.DebugLevel)
	//e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
	//	return func(c echo.Context) error {
	//		return next(c)
	//	}
	//})
	config := handle_func.NewMockConfig()

	e.GET("/proxy", handle_func.GetProxy)              // get current proxy rules
	e.POST("/proxy", handle_func.MakeProxy(config, e)) // add current proxy rules
	e.POST("/config", handle_func.ChangeConfig)
	//e.POST("/proxy/save", handle_func.SaveMockConfigs)

	e.GET("/proxy/mark", controller.GetMark)
	e.POST("/proxy/mark", controller.Mark)

	e.GET("/http_requests", controller.GetHttpRequest)
	e.GET("/ws_messages", controller.GetWsMessage)

	e.DELETE("/proxy/connections", controller.DeleteWsConnRequest)
	e.DELETE("/proxy/ws/delete", controller.DeleteWsMock)

	e.POST("/proxy/ws/message", controller.SendMsgToWs)
	e.GET("/proxy/connections", controller.GetWsConnections)

	//err := handle_func.LoadMockConfigs(config, e)
	//if err != nil {
	//	log.Errorf("error when load config %v", err)
	//}

	//data, err := json.MarshalIndent(e.Routes(), "", "  ")
	//if err != nil {
	//	panic(err)
	//}
	//fmt.Printf("%s", data)
	//e.Logger.Fatal(e.Start("0.0.0.0:1323"))
	//e.Logger.Fatal(e.Start("127.0.0.1:1323"))

	go func() { // for  debug
		log.Println(http.ListenAndServe("0.0.0.0:6060", nil))
	}()

	e.Logger.Fatal(
		e.StartTLS(
			fmt.Sprintf("%s:%s", "0.0.0.0", "1324"), "cert.pem", "key.pem",
		),
	)
}
