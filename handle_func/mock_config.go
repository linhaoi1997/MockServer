package handle_func

import "github.com/labstack/echo/v4"

type MockConfig struct {
	WsAddressMap   map[string]string
	HttpAddressMap map[string]string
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
