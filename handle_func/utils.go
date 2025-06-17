package handle_func

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/PaesslerAG/jsonpath"
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	log "github.com/sirupsen/logrus"
	"github.com/tidwall/sjson"
	"io"
	"mockServer/db"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"
)

type GlobalConfig struct {
	SaveRequest bool `json:"save_request" validate:"required"`
}

func (r *GlobalConfig) Validate() error {
	validate := validator.New()
	return validate.Struct(r)
}

var Config = new(GlobalConfig)
var IntTradeId = 1723320020

func ChangeConfig(c echo.Context) error {
	config := new(GlobalConfig)
	err := c.Bind(config)
	if err != nil {
		return err
	}
	err = config.Validate()
	if err != nil {
		return err
	}
	Config = config

	return c.String(200, `{"result":"success"}`)
}

func convertReplaceParam(replaceParams *[]db.ReplaceParam) *map[string]interface{} {

	var result = make(map[string]interface{})
	for _, replaceParam := range *replaceParams {
		result[replaceParam.Key] = replaceParam.Value
	}
	return &result
}

//func convertMap(oMap *map[string]interface{}) *map[string]interface{} {
//	newMap := make(map[string]interface{})
//	if oMap == nil {
//		return &newMap
//	}
//	for key, value := range *oMap {
//		newMap[key] = interface{}(value)
//	}
//
//	return &newMap
//}

//func convertMapM(oMap *map[string]interface{}) *map[string]map[string]interface{} {
//	newMap := make(map[string]map[string]interface{})
//
//	if oMap == nil {
//		return &newMap
//	}
//
//	for key, value := range *oMap {
//		if strVal, ok := value.(map[string]interface{}); ok {
//			newMap[key] = strVal
//		} else {
//			log.Errorf("Failed to convert value for key %s to map[string]string\n", key)
//		}
//	}
//
//	return &newMap
//}

//func convertMapMM(oMap *map[string]interface{}) *map[string]map[string]map[string]interface{} {
//	newMap := make(map[string]map[string]map[string]interface{})
//
//	if oMap == nil {
//		return &newMap
//	}
//
//	for key, value := range *oMap {
//
//		if strVal, ok := value.(map[string]interface{}); ok {
//			subMap := *convertMapM(&strVal)
//			newMap[key] = subMap
//			log.Info(newMap)
//		} else {
//			log.Errorf("Failed to convert value for key %s to map[string]string\n", key)
//		}
//	}
//
//	return &newMap
//}

func getReqParam(c echo.Context) (string, error) {
	// read request body
	var rBytes []byte
	var rBody string
	var err error

	// get 和 post请求参数不同
	if c.Request().Method == http.MethodGet {
		queryParams := c.QueryParams()
		var params = make(map[string]interface{})
		for k, v := range queryParams { // 因为是list
			if len(v) == 1 {
				params[k] = v[0]
			} else {
				params[k] = v
			}
		}

		rBytes, err = json.Marshal(params)
		if err != nil {
			return "", err
		}
	} else {
		rBytes, err = io.ReadAll(c.Request().Body)
		if err != nil {
			log.Error("read http body failed err:", err)
			return "", err
		}
	}
	rBody = string(rBytes)
	return rBody, nil
}

func setJsonValue(jsonStr string, params *map[string]interface{}, envParams map[string]interface{}) (string, error) {
	reqParams, _ := envParams["req_params"].(string)
	if params != nil {
		for k, v := range *params {
			// handle variable from request
			if reflect.TypeOf(v).Name() == "string" {
				var stringV = v.(string)

				if stringV == "$conn_id" {
					v = envParams["conn_id"]
				} else if strings.HasPrefix(stringV, "$tradeId") {
					ks := strings.Split(stringV[1:], "_")
					num, err := strconv.Atoi(ks[1])
					if err != nil {
						return "", err
					}
					if strings.Contains(stringV, "Int") {
						v = IntTradeId + num
					} else {
						v = strconv.Itoa(IntTradeId + num)
					}
				} else if strings.HasPrefix(stringV, "$") {
					reader := interface{}(nil)
					err := json.Unmarshal([]byte(reqParams), &reader)
					if err != nil {
						return "", err
					}

					v, err = jsonpath.Get("$."+stringV[1:], reader)
					if err != nil {
						return "", err
					}

					if v == nil {
						return "", errors.New(fmt.Sprintf("params %s cannot find key %s", reqParams, stringV[1:]))
					}
				} else if strings.HasPrefix(stringV, "@") { // handle time params
					ks := strings.Split(stringV[1:], "_")
					switch ks[0] {
					case "nano":
						v = time.Now().Nanosecond()
					case "mill":
						v = time.Now().UnixMilli()
					case "micro":
						v = time.Now().UnixNano()
					default:
						v = time.Now().Unix()
					}

					if len(ks) > 1 && ks[len(ks)-1] == "string" {
						v = strconv.FormatInt(v.(int64), 10)
					}
				}
			}

			jsonStr, _ = sjson.Set(jsonStr, k, v)

		}
	}

	return jsonStr, nil
}
