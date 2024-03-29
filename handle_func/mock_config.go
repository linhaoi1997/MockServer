package handle_func

import (
	"github.com/labstack/echo/v4"
	"mockServer/db"
)

type Mode int32

type MockConfig struct {
}

var (
	MockConfigs map[string]*db.RequestConfigBody = make(map[string]*db.RequestConfigBody)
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
			l.AddHttp(e, r.Method, r.LocalPath, r.RemoteAddress)
		} else if r.Proto == "WS" {
			l.AddWs(e, r.Method, r.LocalPath, r.RemoteAddress)
		}
	} else if r.Mode == db.ReplaceFromHistory {
		e.Add(r.Method, r.LocalPath, MakeHttpReplaceFromHistory(r.RemoteAddress, r.LocalPath, convertMap(r.Params)))
	}

	err = db.Conn.Create(r).Error
	return err
}

// AddHttp add http transmit route
func (l *MockConfig) AddHttp(e *echo.Echo, method, localPath string, remoteAddress string) {
	e.Add(method, localPath, MakeHttpTransmit(remoteAddress))
}

// AddWs add ws transmit route
func (l *MockConfig) AddWs(e *echo.Echo, method, localPath string, remoteAddress string) {
	e.Add(method, localPath, MakeWebSocketTransmit(remoteAddress))
}

func NewMockConfig() MockConfig { //constructor
	return MockConfig{}
}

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
			Id:            v.Id,
			Proto:         v.Proto,
			RemoteAddress: v.RemoteAddress,
			Mode:          v.Mode,
			Params:        v.Params,
		}
	}
	return c.JSON(200, result)
}
