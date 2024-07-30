package test

import (
	"encoding/json"
	"fmt"
	"github.com/bitly/go-simplejson"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"mockServer/handle_func"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProxyAdd(t *testing.T) {

	e := echo.New()
	body := `{"proto":"HTTP","method":"GET","local_path":"/*","remote_address":"https://api-testnet.bybit.com","mode":"Transmit"}`
	req := httptest.NewRequest(http.MethodPost, "/v5/proxy", strings.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set("content-type", "application/json")
	c := e.NewContext(req, rec)
	config := handle_func.NewMockConfig()

	if assert.NoError(t, handle_func.MakeProxy(config, e)(c)) {
		assert.Equal(t, rec.Code, 200)
		j, _ := simplejson.NewFromReader(rec.Body)
		retCode, _ := j.Get("result").String()
		assert.Equal(t, retCode, "success")
	}

	data, err := json.MarshalIndent(e.Routes(), "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s", data)
}

func TestProxyError(t *testing.T) {

	e := echo.New()
	body := `{"proto":"HTTP","method":"GET","local_path":"/*","remote_address":"https://api-testnet.bybit.com"}`
	req := httptest.NewRequest(http.MethodPost, "/v5/proxy", strings.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set("content-type", "application/json")
	c := e.NewContext(req, rec)
	config := handle_func.NewMockConfig()

	assert.Error(t, handle_func.MakeProxy(config, e)(c))
	fmt.Print(e.Routes())
}

func TestProxyHttpReplace(t *testing.T) {

	e := echo.New()

	params := make(map[string]map[string]interface{})
	params["HTTP"] = make(map[string]interface{})
	params["HTTP"]["retCode"] = 1
	params["WS"] = make(map[string]interface{})
	params["WS"]["op"] = "hello"

	useFunc, _ := handle_func.MakeHttpReplaceFromHistory("https://api-testnet.bybit.com/v5/market/time", "/v5/market/time", &params, "hello")
	req := httptest.NewRequest(http.MethodGet, "/v5/market/time", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	channel := make(chan []byte)
	cId, remoteAddress := "123asdasd", "wss://stream.bybit.com/v5/private"
	server := handle_func.NewWsServer(nil, &cId, &remoteAddress, nil, &channel, nil)
	handle_func.ManageWsMap.AddServer(server)

	if assert.NoError(t, useFunc(c)) {
		assert.Equal(t, rec.Code, 200)
		fmt.Println(rec.Body)
		j, _ := simplejson.NewFromReader(rec.Body)
		retCode, _ := j.Get("retCode").Int()
		assert.Equal(t, retCode, 1)
		wsMsg := <-channel
		fmt.Println(string(wsMsg))
		assert.True(t, len(wsMsg) > 0)
	}

}
