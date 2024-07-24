package test

import (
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

func TestHttpClientGet(t *testing.T) {

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/v5/market/time", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if assert.NoError(t, handle_func.MakeHttpTransmit("https://api-testnet.bybit.com")(c)) {
		assert.Equal(t, rec.Code, 200)
		j, _ := simplejson.NewFromReader(rec.Body)
		retCode, _ := j.Get("retCode").Int()
		assert.Equal(t, retCode, 0)
		retMsg, _ := j.Get("retMsg").String()
		assert.Equal(t, retMsg, "OK")
	}
}

func TestHttpClientGetAll(t *testing.T) {

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/posts", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if assert.NoError(t, handle_func.MakeHttpTransmit("https://jsonplaceholder.typicode.com")(c)) {
		fmt.Println(rec.Body.String())
		assert.Equal(t, rec.Code, 200)
	}
}

func TestHttpClientPost(t *testing.T) {

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/posts", strings.NewReader(`{"title":"foo","body":"bar","userId":1}`))
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if assert.NoError(t, handle_func.MakeHttpTransmit("https://jsonplaceholder.typicode.com")(c)) {
		fmt.Println(rec.Body.String())
		assert.Equal(t, rec.Code, 201)
		j, _ := simplejson.NewFromReader(rec.Body)
		id, _ := j.Get("id").Int()
		assert.Equal(t, id, 101)
	}
}

func TestHttpClientPut(t *testing.T) {

	e := echo.New()
	req := httptest.NewRequest(http.MethodPatch, "/posts/1", strings.NewReader(`{"title":"foo","userId":1}`))
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if assert.NoError(t, handle_func.MakeHttpTransmit("https://jsonplaceholder.typicode.com")(c)) {
		fmt.Println(rec.Body.String())
		assert.Equal(t, rec.Code, 200)
		j, _ := simplejson.NewFromReader(rec.Body)
		id, _ := j.Get("id").Int()
		assert.Equal(t, id, 1)
	}
}

func TestHttpClientDelete(t *testing.T) {

	e := echo.New()
	req := httptest.NewRequest(http.MethodDelete, "/posts/1", strings.NewReader(`{"title":"foo","userId":1}`))
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if assert.NoError(t, handle_func.MakeHttpTransmit("https://jsonplaceholder.typicode.com")(c)) {
		fmt.Println(rec.Body.String())
		assert.Equal(t, rec.Code, 200)
	}
}

func TestJSON(t *testing.T) {

	jsonB := `{"a":"1"}`
	j, _ := simplejson.NewFromReader(strings.NewReader(jsonB))
	id := j.Get("b").Interface()
	fmt.Println(id)
	assert.Equal(t, id, nil)
}
