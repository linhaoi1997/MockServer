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

	config.AddWs(e, "GET", "/v5/public/spot", "wss://stream-testnet.bybit.com/v5/public/spot")
	config.AddHttp(e, "GET", "/v5/market/time", "https://api-testnet.bybit.com")

	data, err := json.MarshalIndent(e.Routes(), "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s", data)
	e.Logger.Fatal(e.Start("127.0.0.1:1323"))
}
