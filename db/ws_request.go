package db

import (
	"encoding/json"
	"fmt"
	"gorm.io/gorm"
	"time"
)

type WsMessage struct {
	gorm.Model
	ID         *uint64                 `gorm:"column:id;autoIncrement;uniqueIndex"`
	ConnId     *string                 `gorm:"index"`
	Url        *string                 `gorm:"index"`
	FromClient *bool                   `gorm:"index"`
	WsMessage  *map[string]interface{} `gorm:"serializer:json"`
	Mark       *string                 `gorm:"index"` //mark ws message type，because cannot analyse it from msg
	CreatedAt  *time.Time
}

func (r *WsMessage) Print() {
	res, _ := json.Marshal(r)

	fmt.Println(string(res))
}
