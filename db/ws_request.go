package db

import (
	"gorm.io/gorm"
	"time"
)

type WsMessage struct {
	gorm.Model
	Id            *uint64                 `gorm:"column:id;autoIncrement;uniqueIndex"`
	ConnId        *string                 `gorm:"index"`
	Url           *string                 `gorm:"index"`
	FromClient    *bool                   `gorm:"index"`
	WsMessage     *map[string]interface{} `gorm:"serializer:json"`
	RelatedId     *uint64                 `gorm:"index"` //一发n回 or 一发一回
	RelatedHttpId *uint64                 //一发n回 or 一发一回
	Mark          *string                 //mark ws message type，because cannot analyse it from msg
	CreatedAt     *time.Time
}
