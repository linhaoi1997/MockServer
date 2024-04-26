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
	"testing"
)

func TestGetHttpRequest(t *testing.T) {

	e := echo.New()
	params := url.Values{}
	params.Add("id", "1")
	target := "/http_requests?" + params.Encode()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if assert.NoError(t, controller.GetHttpRequest(c)) {
		assert.Equal(t, rec.Code, 200)
		j, _ := simplejson.NewFromReader(rec.Body)
		fmt.Println(j)
		//retCode, _ := j.Get("result").String()
		//assert.Equal(t, retCode, "success")

	}

	data, err := json.MarshalIndent(e.Routes(), "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s", data)
}
