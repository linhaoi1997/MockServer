package handle_func

import (
	"encoding/json"
	"github.com/labstack/echo/v4"
	"github.com/mitchellh/mapstructure"
	"mockServer/db"
)

type Mode int32

type MockConfig struct {
}

var (
	MockConfigs map[string]*db.RequestConfigBody = make(map[string]*db.RequestConfigBody)
	//localFileName                                  = "data/ids.json"
)

// AddConfig is the entrance of all set route config
func (l *MockConfig) AddConfig(e *echo.Echo, r *db.RequestConfigBody) error {
	err := r.Validate()
	if err != nil {
		return err
	}
	MockConfigs[r.Method+r.LocalPath] = r

	if r.Mode == db.Transmit {
		if r.Proto == "HTTP" {
			e.Add(r.Method, r.LocalPath, MakeHttpTransmit(r.RemoteAddress))
		} else if r.Proto == "WS" {
			e.Add(r.Method, r.LocalPath, MakeWebSocketTransmit(r.RemoteAddress))
		}
	} else if r.Mode == db.ReplaceFromHistory {
		params := make(map[string]map[string]interface{})
		err = mapstructure.Decode(r.Params, &params)
		if err != nil {
			return err
		}
		useFunc, err := MakeHttpReplaceFromHistory(r.RemoteAddress, r.LocalPath, &params, r.Mark)
		if err != nil {
			return err
		}
		e.Add(r.Method, r.LocalPath, useFunc)
	} else if r.Mode == db.ReplaceWsFromHistory {
		params := make(map[string]map[string]map[string]interface{})
		err = mapstructure.Decode(r.Params, &params)
		if err != nil {
			return err
		}
		reqParams := WsReplaceReqParams{
			RemoteAddress: r.RemoteAddress,
			ReplaceParams: params,
		}
		useFunc, err := MakeWebSocketReplaceFromHistory(reqParams)

		if err != nil {
			return err
		}
		e.Add(r.Method, r.LocalPath, useFunc)
	} else if r.Mode == db.MockHttp {
		var params db.MockHttpParams
		jsonParams, err := json.Marshal(*r.Params)
		if err != nil {
			return err
		}

		err = json.Unmarshal(jsonParams, &params)
		if err != nil {
			return err
		}

		useFunc := MakeHttpMock(&params)
		e.Add(r.Method, r.LocalPath, useFunc)

	} else if r.Mode == db.MockWs {
		var params db.MockWsParams
		jsonParams, err := json.Marshal(*r.Params)
		if err != nil {
			return err
		}

		err = json.Unmarshal(jsonParams, &params)
		if err != nil {
			return err
		}

		useFunc := MakeWsMock(&params)
		e.Add(r.Method, r.LocalPath, useFunc)
	}

	if r.ID == nil {
		err = db.Conn.Create(r).Error
	}
	return err
}

func NewMockConfig() MockConfig { //constructor
	return MockConfig{}
}

// 有点麻烦，ws是按照关键字有很多规则，但是目前的数据结构是map，就算改成list也可能出现越来越长的问题，会比较复杂，暂时先不搞

//func SaveMockConfigs(c echo.Context) error {
//	ids := make([]uint64, 0)
//	for _, v := range MockConfigs {
//		ids = append(ids, *v.ID)
//	}
//
//	jsonData, err := json.MarshalIndent(ids, "", "  ")
//	if err != nil {
//		log.Errorf("Error marshaling to JSON: %v\n", err)
//		return err
//	}
//
//	err = os.WriteFile(localFileName, jsonData, 0644) // 0644 文件权限
//	if err != nil {
//		log.Errorf("Error writing JSON to file: %v\n", err)
//		return err
//	}
//
//	return c.String(200, `{"result":"success"}`)
//
//}

//func LoadMockConfigs(r MockConfig, e *echo.Echo) error {
//	jsonData, err := os.ReadFile(localFileName)
//	if err != nil {
//		log.Errorf("Error reading JSON file: %v\n", err)
//		return err
//	}
//
//	var ids []int
//
//	err = json.Unmarshal(jsonData, &ids)
//	if err != nil {
//		log.Errorf("Error unmarshaling JSON: %v\n", err)
//		return err
//	}
//
//	requestBodys, err := db.GetRequestConfigBodys(ids)
//	if err != nil {
//		return err
//	}
//
//	for _, rb := range *requestBodys {
//		log.Infof("try to recover proxies %v", *rb)
//		err := r.AddConfig(e, rb)
//		if err != nil {
//			return err
//		}
//	}
//
//	return nil
//}

// MakeProxy gen the func that echo use to handle the proxy
func MakeProxy(r MockConfig, e *echo.Echo) func(c echo.Context) error {

	return func(c echo.Context) error {
		rb := new(db.RequestConfigBody)

		err := c.Bind(rb)
		if err != nil {
			return err
		}

		err = r.AddConfig(e, rb)
		if err != nil {
			return err
		}

		return c.String(200, `{"result":"success"}`)
	}
}

type RequestConfigBodyDTO struct {
	Id            *uint64
	Proto         string
	RemoteAddress string
	Mode          string
	Params        *map[string]interface{}
}

// GetProxy return all proxy routes
func GetProxy(c echo.Context) error {
	result := make(map[string]*RequestConfigBodyDTO)
	for k, v := range MockConfigs {
		result[k] = &RequestConfigBodyDTO{
			Id:            v.ID,
			Proto:         v.Proto,
			RemoteAddress: v.RemoteAddress,
			Mode:          v.Mode,
			Params:        v.Params,
		}
	}
	return c.JSON(200, result)
}
