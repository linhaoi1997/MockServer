package db

import (
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
	"time"
)

const (
	Transmit = "Transmit"
	//ReplaceFromHistory = "ReplaceFromHistory"
)

type RequestConfigBody struct {
	gorm.Model
	Id            *uint64                 `gorm:"column:id;autoIncrement;uniqueIndex"`
	Proto         string                  `gorm:"index" json:"proto" validate:"required,oneof=HTTP WS"`
	Method        string                  `gorm:"index" json:"method" validate:"required,oneof=GET POST PUT DELETE HEAD"`
	LocalPath     string                  `gorm:"index" json:"local_path" validate:"required"`
	RemoteAddress string                  `gorm:"index" json:"remote_address" validate:"required"`
	Mode          string                  `gorm:"index" json:"mode" validate:"required,oneof=Transmit ReplaceFromHistory"`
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
