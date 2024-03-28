package handle_func

import (
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"mockServer/db"
)

type Mode int32

type MockConfig struct {
	WsAddressMap   map[string]string
	HttpAddressMap map[string]string
}

func (l *MockConfig) AddConfig(e *echo.Echo, r *db.RequestConfigBody) error {
	validate := validator.New()
	err := validate.Struct(r)
	if err != nil {
		return err
	}

	if r.Mode == "Transmit" {
		if r.Proto == "HTTP" {
			l.AddHttp(e, r.Method, r.LocalPath, r.RemoteAddress)
		} else if r.Proto == "WS" {
			l.AddWs(e, r.Method, r.LocalPath, r.RemoteAddress)
		}
	}

	err = db.Conn.Create(r).Error
	return err
}

func (l *MockConfig) AddHttp(e *echo.Echo, method, localPath string, remoteAddress string) {
	l.HttpAddressMap[method+localPath] = remoteAddress
	e.Add(method, localPath, MakeHttpTransmit(remoteAddress))
}

func (l *MockConfig) AddWs(e *echo.Echo, method, localPath string, remoteAddress string) {
	l.WsAddressMap[method+localPath] = remoteAddress
	e.Add(method, localPath, MakeWebSocketTransmit(remoteAddress))
}

func NewMockConfig() MockConfig {
	return MockConfig{
		WsAddressMap:   make(map[string]string),
		HttpAddressMap: make(map[string]string),
	}
}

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
