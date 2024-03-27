package main

import (
	"encoding/json"
	"fmt"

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

	config.AddWs(e, "GET", "/v5/private", "wss://stream-testnet.bybit.com")
	//config.AddWs(e, "GET", "/ws/*", "wss://ws.okx.com:8443")
	config.AddHttp(e, "GET", "/v5/*", "https://api-testnet.bybit.com")
	config.AddHttp(e, "POST", "/v5/*", "https://api-testnet.bybit.com")

	data, err := json.MarshalIndent(e.Routes(), "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s", data)
	e.Logger.Fatal(e.Start("0.0.0.0:1323"))
}
