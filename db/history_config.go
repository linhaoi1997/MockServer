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
	//ReplaceAllFromHistory = "ReplaceAllFromHistory" // 从最近一次历史接口获取数据，并且并针对json进行改动
)

type RequestConfigBody struct {
	gorm.Model
	ID            *uint64                 `gorm:"column:id;autoIncrement;uniqueIndex"`
	Proto         string                  `gorm:"index" json:"proto" validate:"required,oneof=HTTP WS"`
	Method        string                  `gorm:"index" json:"method" validate:"required,oneof=GET POST PUT DELETE HEAD"`
	LocalPath     string                  `gorm:"index" json:"local_path" validate:"required"`
	RemoteAddress string                  `gorm:"index" json:"remote_address" validate:"required"`
	Mode          string                  `gorm:"index" json:"mode" validate:"required,oneof=Transmit ReplaceFromHistory ReplaceWsFromHistory"`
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
