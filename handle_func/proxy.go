package handle_func

import (
	"github.com/labstack/echo/v4"
	log "github.com/sirupsen/logrus"
	"mockServer/utils"
	"strconv"
	"time"
)

func ProxyHttpRequest(c echo.Context, envParams map[string]interface{}, reqBody []byte, changeRule *utils.ChangeRule) []byte {
	switch changeRule.Name {
	case utils.ChangeHeader:
		c.Request().Header.Set(changeRule.Key, changeRule.Value)
	case utils.Delay:
		t, err := strconv.Atoi(changeRule.Value)
		if err != nil {
			log.Errorf("invalid time %s", changeRule.ToString())
		}
		time.Sleep(time.Duration(t) * time.Second)
	case utils.ChangeJSONPath:
		sBody := string(reqBody)
		replace := make(map[string]interface{})
		replace[changeRule.Key] = changeRule.Value
		nBody, err := setJsonValue(sBody, &replace, envParams)
		if err != nil {
			log.Error(err)
		} else {
			reqBody = []byte(nBody)
		}
	case utils.Drop:
		return nil
	default:
		log.Errorf("unknown rule  %s for proxy http request", changeRule.ToString())
	}
	return reqBody
}

func ProxyHttpResponse(c echo.Context, envParams map[string]interface{}, respBody string, changeRule *utils.ChangeRule) *string {
	switch changeRule.Name {
	case utils.ChangeHeader:
		c.Response().Header().Set(changeRule.Key, changeRule.Value)
	case utils.Delay:
		t, err := strconv.Atoi(changeRule.Value)
		if err != nil {
			log.Errorf("invalid time %s", changeRule.ToString())
		}
		time.Sleep(time.Duration(t) * time.Second)
	case utils.ChangeJSONPath:
		replace := make(map[string]interface{})
		replace[changeRule.Key] = changeRule.Value
		nBody, err := setJsonValue(respBody, &replace, envParams)
		if err != nil {
			log.Error(err)
		} else {
			respBody = nBody
		}
	case utils.Drop:
		return nil
	default:
		log.Errorf("unknown rule  %s for proxy http request", changeRule.ToString())
	}
	return &respBody
}

// ProxyWsMessage 异步调用
func ProxyWsMessage(msg string, envParams map[string]interface{}, channel chan []byte, changeRule *utils.ChangeRule) {
	switch changeRule.Name {
	case utils.Delay:
		t, err := strconv.Atoi(changeRule.Value)
		if err != nil {
			log.Errorf("invalid time %s", changeRule.ToString())
		}
		time.Sleep(time.Duration(t) * time.Second)
	case utils.ChangeJSONPath:
		replace := make(map[string]interface{})
		replace[changeRule.Key] = changeRule.Value
		nBody, err := setJsonValue(msg, &replace, envParams)
		if err != nil {
			log.Error(err)
		} else {
			msg = nBody
		}
	case utils.Drop:
		return
	default:
		log.Errorf("unknown rule  %s for proxy http request", changeRule.ToString())
	}

	channel <- []byte(msg)
	return

}
