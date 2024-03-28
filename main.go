package main

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/gommon/log"
	"mockServer/handle_func"
)

func main() {
	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	if l, ok := e.Logger.(*log.Logger); ok {
		l.SetHeader("${time_rfc3339_nano} ${level} ${short_file} ${line}: ")
	}
	e.Logger.SetLevel(log.DEBUG)
	//e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
	//	return func(c echo.Context) error {
	//		return next(c)
	//	}
	//})
	config := handle_func.NewMockConfig()
	//config.AddWs(e, "GET", "/v5/private", "wss://stream-testnet.bybit.com")
	//config.AddHttp(e, "GET", "/*", "https://api-testnet.bybit.com")
	//config.AddHttp(e, "POST", "/*", "https://api-testnet.bybit.com")

	e.POST("/proxy", handle_func.MakeProxy(config, e))

	//data, err := json.MarshalIndent(e.Routes(), "", "  ")
	//if err != nil {
	//	panic(err)
	//}
	//fmt.Printf("%s", data)
	//e.Logger.Fatal(e.Start("0.0.0.0:1323"))
	e.Logger.Fatal(e.Start("127.0.0.1:1323"))
}
