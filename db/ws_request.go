package db

import (
	"encoding/json"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"time"
)

type WsMessage struct {
	gorm.Model
	ID           *uint64                 `gorm:"column:id;autoIncrement;uniqueIndex"`
	ConnId       *string                 `gorm:"index"`
	Url          *string                 `gorm:"index"`
	FromClient   *bool                   `gorm:"index"`
	WsMessage    *map[string]interface{} `gorm:"serializer:json"`
	Mark         *string                 `gorm:"index"` // WS_PING/HTTP_TRADE
	RelatedWsUrl *string                 `gorm:"index"` // ws 也可能关联ws
	KeyWord      *string                 `gorm:"index"` // 通过key word标注client 端的消息类型
	CreatedAt    *time.Time
}

func (r *WsMessage) Print() {
	res, _ := json.Marshal(r)
	log.Info(string(res))
}
