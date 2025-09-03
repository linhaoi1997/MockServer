package handle_func

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/labstack/echo/v4"
	log "github.com/sirupsen/logrus"
	"io"
	"mockServer/db"
	"net/http"
	"net/url"
	"time"
)

func saveHttpRequest(req *http.Request, resp *http.Response, rBody *string, sBody *string) error {
	if !Config.SaveRequest {
		return nil
	}
	var (
		uri    = req.URL.String()
		path   = req.URL.Path
		host   = req.URL.Host
		method = req.Method
	)
	err := db.Conn.Create(&db.HttpRequest{
		Url:             &uri,
		Path:            &path,
		Host:            &host,
		Method:          &method,
		RequestHeaders:  &req.Header,
		RequestBody:     rBody,
		StatusCode:      &resp.StatusCode,
		ResponseHeaders: &resp.Header,
		ResponseBody:    sBody,
	}).Error
	return err
}

func CreateUrl(originUrl string, copyUrl *url.URL) (*url.URL, error) {
	rUrl, err := url.Parse(originUrl)
	if err != nil {
		return rUrl, err
	}
	rUrl.Path = copyUrl.Path
	rUrl.RawQuery = copyUrl.RawQuery
	rUrl.Fragment = copyUrl.Fragment
	return rUrl, nil
}

func makeRequest(c echo.Context, remoteAddress string) (*http.Response, string, error) {
	var (
		req    *http.Request
		resp   *http.Response
		err    error
		client = &http.Client{
			Timeout: time.Second * 5,
		}
		rBytes, sBytes []byte
		rBody, sBody   string
	)
	httpUrl, e := CreateUrl(remoteAddress, c.Request().URL)
	if e != nil {
		log.Error(e)
		return resp, sBody, err
	}
	log.Infof("http proxy request to %s start", remoteAddress)

	// read request body
	rBytes, err = io.ReadAll(c.Request().Body)
	if err != nil {
		log.Error("read http body failed err:", err)
		return resp, sBody, err
	}
	rBody = string(rBytes)

	// prepare send request
	req, err = http.NewRequest(c.Request().Method, httpUrl.String(), bytes.NewBuffer(rBytes))
	if err != nil {
		log.Error("prepare send http failed err:", err)
		return resp, sBody, err
	}

	// proxy header
	for k, v := range c.Request().Header {
		if len(v) > 0 {
			req.Header.Set(k, v[0])
		}
	}
	log.Infof("header: %s", req.Header)

	// send http request
	resp, err = client.Do(req)
	if err != nil {
		log.Error("send http failed err:", err)
		return resp, sBody, err
	}

	log.Infof("http proxy request to %s end", remoteAddress)

	// read body
	sBytes, err = io.ReadAll(resp.Body)
	if err != nil {
		log.Error("response read failed err:", err)
		return resp, sBody, err
	}
	sBody = string(sBytes)

	// use proxy resp header as user resp header
	for k, v := range resp.Header {
		if len(v) > 0 {
			c.Response().Header().Set(k, v[0])
		}
	}

	err = saveHttpRequest(req, resp, &rBody, &sBody)
	return resp, sBody, err
}

func MakeHttpTransmit(remoteAddress string) func(echo.Context) error {
	return func(c echo.Context) error {
		log.Info("transmit start")
		resp, sBody, err := makeRequest(c, remoteAddress)
		if err != nil {
			return err
		}

		log.Info("resp body", sBody)

		//c.Response().Header().Set("Transfer-Encoding", "chunked")
		//c.Response().Header().Del("content-length")
		return c.String(resp.StatusCode, sBody)
	}

}

func MakeHttpMock(params *db.MockHttpParams) func(echo.Context) error {

	return func(c echo.Context) error {

		envParams := make(map[string]interface{})
		reqParams, err := getReqParam(c)
		envParams["req_params"] = reqParams
		if err != nil {
			return err
		}

		if params.ReplaceParams != nil {
			params.Data, err = setJsonValue(params.Data, convertReplaceParam(params.ReplaceParams), envParams)
			if err != nil {
				return err
			}
		}

		for _, wsMsg := range *params.WsMessages {
			if wsMsg.ReplaceParams != nil {
				wsMsg.Data, err = setJsonValue(wsMsg.Data, convertReplaceParam(wsMsg.ReplaceParams), envParams)
				if err != nil {
					return err
				}
			}
			ManageWsMap.SendMsgToChannel(wsMsg.Url, wsMsg.Data, "")
		}
		IntTradeId += 10
		return c.String(params.StatusCode, params.Data)
	}
}

// MakeHttpReplaceFromHistory single req replace the resp
func MakeHttpReplaceFromHistory(remoteAddress string, localPath string, replaceParams *map[string]map[string]interface{}, mark string) (func(echo.Context) error, error) {
	result := new(db.HttpRequest)
	uri, err := url.Parse(remoteAddress)
	if err != nil {
		return nil, err
	}

	err = db.Conn.Model(&db.HttpRequest{}).
		Where("host = ? and path = ? and mark = ?", uri.Host, localPath, mark).Last(&result).Error

	if err != nil {
		return nil, err
	}

	if result.ID == nil {
		return nil, errors.New(fmt.Sprintf("not found address %s records with mark", remoteAddress))
	}
	log.Info("history resp body", *result.ResponseBody)
	log.Info("replace config", *replaceParams)

	httpReplaceParams := (*replaceParams)["HTTP"]

	// handle related ws messages
	var wsReplaceParams map[string]interface{}
	wsMessages := new([]db.WsMessage)
	wsMessageStrings := make([]string, 0)
	if result.RelatedWsUrl != nil {
		err = db.Conn.Model(&db.WsMessage{}).
			Where("url = ? and mark = ? and from_client = false", result.RelatedWsUrl, result.Mark).Find(&wsMessages).Error

		if len(*wsMessages) == 0 {
			log.Errorf("no related ws messages for url %s and mark %s", *result.RelatedWsUrl, *result.Mark)
		} else {
			wsReplaceParams = (*replaceParams)["WS"]
			for _, wsMessage := range *wsMessages {
				wsMessageStr, _ := json.Marshal(wsMessage.WsMessage)
				wsMessageStrings = append(wsMessageStrings, string(wsMessageStr))
			}
			log.Infof("related ws messages %v", wsMessageStrings)
		}
	}

	return func(c echo.Context) error {
		body := *result.ResponseBody
		// replace http response
		envParams := make(map[string]interface{})

		if httpReplaceParams != nil {
			var reqParams string
			reqParams, err = getReqParam(c)
			envParams["req_params"] = reqParams
			body, err = setJsonValue(body, &httpReplaceParams, envParams)
			if err != nil {
				return err
			}
		}

		// send msg to related url
		go func() {
			log.Infof("RelatedWsUrl %s", *result.RelatedWsUrl)

			if result.RelatedWsUrl != nil && len(wsMessageStrings) > 0 {
				for _, wsMessageStr := range wsMessageStrings {
					if wsReplaceParams != nil {
						wsMessageStr, err = setJsonValue(wsMessageStr, &wsReplaceParams, envParams)
						log.Infof("send msg %s to %s", wsMessageStr, remoteAddress)
					}
					ManageWsMap.SendMsgToChannel(*result.RelatedWsUrl, wsMessageStr, "")
				}
			}
		}()

		return c.String(*result.StatusCode, body)
	}, nil
}
