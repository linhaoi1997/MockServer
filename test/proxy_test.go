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
