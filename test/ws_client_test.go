package test

import (
	"encoding/json"
	"fmt"
	"github.com/bitly/go-simplejson"
	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
	"github.com/stretchr/testify/assert"
	"mockServer/db"
	"mockServer/handle_func"
	"os"
	"testing"
	"time"
)

var EchoExample = echo.New()

func TestMain(m *testing.M) {
	if l, ok := EchoExample.Logger.(*log.Logger); ok {
		l.SetHeader("${time_rfc3339_nano} ${level} ${short_file} ${line}: ")
	}
	EchoExample.Logger.SetLevel(log.DEBUG)

	data, err := json.MarshalIndent(EchoExample.Routes(), "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s", data)
	go func() { EchoExample.Logger.Fatal(EchoExample.Start("127.0.0.1:13232")) }()
	// 调用 m.Run() 启动测试
	code := m.Run()
	// 退出程序并返回状态码
	os.Exit(code)
}

func startServer(req *db.RequestConfigBody) {
	//start server

	config := handle_func.NewMockConfig()
	aErr := config.AddConfig(EchoExample, req)
	if aErr != nil {
		panic(aErr)
	}
}

func TestClient(t *testing.T) {
	startServer(&db.RequestConfigBody{
		Proto:         "WS",
		Method:        "GET",
		RemoteAddress: "wss://stream-testnet.bybit.com/v5/public/spot",
		Mode:          "Transmit",
		LocalPath:     "/v5/public/spot",
	})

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

func TestClient2(t *testing.T) {
	var m = make(map[string]interface{})
	m["hello"] = map[string]string{"op": "hello"}
	startServer(&db.RequestConfigBody{
		Proto:         "WS",
		Method:        "GET",
		RemoteAddress: "wss://stream.bybit.com/v5/private",
		Mode:          "ReplaceWsFromHistory",
		LocalPath:     "/v5/private",
		Params:        &m,
	})

	// call
	client, _ := handle_func.NewWsClient("ws://127.0.0.1:13232/v5/private")

	time.Sleep(1)
	client.WriteChannel <- []byte(`{"name":"hello"}`)

	time.Sleep(1)
	msg := <-client.ReadChannel
	fmt.Println(string(msg))
	msg = <-client.ReadChannel
	fmt.Println(string(msg))

	j, _ := simplejson.NewJson(msg)
	op, _ := j.Get("op").String()
	assert.Equal(t, op, "hello")
	succ, _ := j.Get("success").Bool()
	assert.Equal(t, succ, false)
}

func TestClient3(t *testing.T) {
	var m = make(map[string]interface{})
	m["hello"] = map[string]string{"op": "hello"}
	startServer(&db.RequestConfigBody{
		Proto:         "WS",
		Method:        "GET",
		RemoteAddress: "wss://stream.bybit.com/v5/private",
		Mode:          "ReplaceWsFromHistory",
		LocalPath:     "/v5/private",
		Params:        &m,
	})

	// call
	client, _ := handle_func.NewWsClient("ws://127.0.0.1:13232/v5/private")

	time.Sleep(1)
	handle_func.SendMsgToChannel("wss://stream.bybit.com/v5/private", "test", "")

	time.Sleep(1)
	msg := <-client.ReadChannel
	fmt.Println(string(msg))
}
