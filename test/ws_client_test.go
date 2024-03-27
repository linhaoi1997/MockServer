package test

import (
	"encoding/json"
	"fmt"
	"github.com/bitly/go-simplejson"
	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
	"github.com/stretchr/testify/assert"
	"mockServer/handle_func"
	"testing"
	"time"
)

func startServer() {
	//start server
	e := echo.New()

	if l, ok := e.Logger.(*log.Logger); ok {
		l.SetHeader("${time_rfc3339_nano} ${level} ${short_file} ${line}: ")
	}
	e.Logger.SetLevel(log.DEBUG)
	config := handle_func.NewMockConfig()

	config.AddWs(e, "GET", "/v5/public/spot", "wss://stream-testnet.bybit.com/v5/public/spot")

	data, err := json.MarshalIndent(e.Routes(), "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s", data)
	go func() { e.Logger.Fatal(e.Start("127.0.0.1:13232")) }()
}

func TestClient(t *testing.T) {
	startServer()

	// call
	client, _ := handle_func.NewWsClient("ws://127.0.0.1:13232/v5/public/spot")

	time.Sleep(1)
	client.WriteChannel <- []byte(`{"name":"yes"}`)

	time.Sleep(1)
	msg := <-client.ReadChannel
	fmt.Println(string(msg))

	j, _ := simplejson.NewJson(msg)
	suc, _ := j.Get("success").Bool()
	assert.Equal(t, suc, false)
	retMsg, _ := j.Get("ret_msg").String()
	assert.Equal(t, retMsg, "op required!")
}
