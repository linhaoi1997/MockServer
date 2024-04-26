package test

import (
	"encoding/json"
	"fmt"
	"github.com/bitly/go-simplejson"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"mockServer/controller"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestMarkAdd(t *testing.T) {

	e := echo.New()
	body := `{"proto":"HTTP","host":"api-testnet.bybit.com","path":"/v5/market/time","mark":"time","http_id":42,"related_ws_url":"www.ceshi.com"}`
	req := httptest.NewRequest(http.MethodPost, "/proxy/mark", strings.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set("content-type", "application/json")
	c := e.NewContext(req, rec)

	if assert.NoError(t, controller.Mark(c)) {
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

func TestMarkAddWs(t *testing.T) {

	e := echo.New()
	body := `{"proto":"WS","url":"wss://ws.okx.com:8443/ws/v5/public","mark":"hello2","message_ids":[1,2],"related_ws_url":"www.ceshi.com"}`
	req := httptest.NewRequest(http.MethodPost, "/proxy/mark", strings.NewReader(body))
	rec := httptest.NewRecorder()
	req.Header.Set("content-type", "application/json")
	c := e.NewContext(req, rec)

	if assert.NoError(t, controller.Mark(c)) {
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

func TestGetAllMarks(t *testing.T) {

	e := echo.New()
	params := url.Values{}
	params.Add("proto", "WS")
	params.Add("url", "wss://ws.okx.com:8443/ws/v5/public")
	params.Add("mark", "hello2")
	target := "/proxy/mark?" + params.Encode()

	req := httptest.NewRequest(http.MethodGet, target, nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if assert.NoError(t, controller.GetMark(c)) {
		assert.Equal(t, rec.Code, 200)
		fmt.Println(rec.Body)
	}

}

func TestGetAllMarksHTTP(t *testing.T) {

	e := echo.New()
	params := url.Values{}
	params.Add("proto", "HTTP")
	params.Add("host", "api-testnet.bybit.com")
	params.Add("path", "/v5/market/time")
	params.Add("mark", "time")
	target := "/proxy/mark?" + params.Encode()

	req := httptest.NewRequest(http.MethodGet, target, nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if assert.NoError(t, controller.GetMark(c)) {
		assert.Equal(t, rec.Code, 200)
		fmt.Println(rec.Body)
	}

}
