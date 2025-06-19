package db

import (
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
	"time"
)

const (
	Transmit             = "Transmit"             // 透传
	ReplaceFromHistory   = "ReplaceFromHistory"   // 从最近一次历史接口获取数据，并针对json进行改动
	ReplaceWsFromHistory = "ReplaceWsFromHistory" // 从最近一次历史接口获取数据，并针对json进行改动
	MockHttp             = "MockHttp"             // 自定义http的回包，及对应ws mock的数据, 配合transmit模式，匹配不到
	MockWs               = "MockWs"               // 自定义ws的回包，及对应ws mock的数据，配合transmit模式
	//ReplaceAllFromHistory = "ReplaceAllFromHistory" // 从最近一次历史接口获取数据，并且并针对json进行改动
)

type ReplaceParam struct {
	Key   string
	Value string
}

type MockWsParams struct {
	Url        string    `json:"url"`         // 标记本连接属于哪个url
	KeyWord    string    `json:"key_word"`    // 匹配包含这个key word的消息，匹配不到放弃
	WsMessages []WsParam `json:"ws_messages"` // 可以往本url和其他url发回包的ws消息
}

type WsParam struct {
	Url           string          `json:"url"`            // 发送到哪个url
	Data          string          `json:"data"`           // 发送消息的基本数据
	ReplaceParams *[]ReplaceParam `json:"replace_params"` // 发送消息的替换参数
	BroadCast     bool            `json:"broad_cast"`     // 发送往哪个url
}

type MockHttpParams struct {
	StatusCode    int                `json:"status_code"`    // http status code
	Data          string             `json:"data"`           // 发送消息的基本数据
	ReplaceParams *[]ReplaceParam    `json:"replace_params"` // 发送消息的替换参数
	WsMessages    *[]WsParam         `json:"ws_messages"`    // 可以往现在连接的ws发消息
	Headers       *map[string]string `json:"headers"`        // headers
}

//type TransmitParams struct {
//	ReplaceParams []ReplaceParam `json:"replace_params"`
//}
//
//type ReplaceFromHistoryParams struct {
//	HTTP []ReplaceParam `json:"HTTP"`
//	WS   []ReplaceParam `json:"WS"`
//}
//
//type ReplaceWsFromHistoryParams struct {
//	Data map[string]ReplaceParam `json:"data"`
//}

type RequestConfigBody struct {
	gorm.Model
	ID            *uint64                 `gorm:"column:id;autoIncrement;uniqueIndex"`
	Proto         string                  `gorm:"index" json:"proto" validate:"required,oneof=HTTP WS"`
	Method        string                  `gorm:"index" json:"method" validate:"required,oneof=GET POST PUT DELETE HEAD"`
	LocalPath     string                  `gorm:"index" json:"local_path" validate:"required"`
	RemoteAddress string                  `gorm:"index" json:"remote_address" validate:"required"`
	Mode          string                  `gorm:"index" json:"mode" validate:"required,oneof=Transmit ReplaceFromHistory ReplaceWsFromHistory MockHttp MockWs"`
	Mark          string                  `gorm:"index" json:"mark" validate:"required_if=Mode ReplaceFromHistory"`
	Params        *map[string]interface{} `gorm:"serializer:json" json:"params"`
	CreatedAt     *time.Time
}

func (RequestConfigBody) TableName() string {
	return "history_config"
}

func (r *RequestConfigBody) Validate() error {
	validate := validator.New()
	return validate.Struct(r)
}

func (r *RequestConfigBody) GetConfigs(ids []int) (*[]*RequestConfigBody, error) {
	query := Conn.Model(&RequestConfigBody{})
	query = query.Where("ids in ?", ids)
	results := new([]*RequestConfigBody)

	err := query.Find(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}

type RequestConfigChangeRule struct {
	gorm.Model
	ID         *uint64 `gorm:"column:id;autoIncrement;uniqueIndex"`
	Name       string  `json:"name" gorm:"index:idx_key"`
	Key        string  `json:"key" gorm:"index:idx_key"`
	Value      string  `json:"value" gorm:"index:idx_key"`
	FromClient bool    `json:"from_client" gorm:"index:idx_key"`

	RequestConfigBodyId int               `json:"request_config_body_id" gorm:"index"`
	RequestConfigBody   RequestConfigBody `gorm:"foreignKey:RequestConfigBodyId"`
	CreatedAt           *time.Time
}

func (RequestConfigChangeRule) TableName() string {
	return "history_config"
}

func (r *RequestConfigChangeRule) Validate() error {
	validate := validator.New()
	return validate.Struct(r)
}
