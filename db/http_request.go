package db

import (
	"encoding/json"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"net/http"
	"time"
)

type HttpRequest struct {
	gorm.Model
	ID              *uint64      `gorm:"column:id;autoIncrement;uniqueIndex"`
	Url             *string      `gorm:"index"`
	Host            *string      `gorm:"index"`
	Path            *string      `gorm:"index"`
	Method          *string      `gorm:"index"`
	RequestHeaders  *http.Header `gorm:"serializer:json"`
	RequestBody     *string      `gorm:"serializer:json"`
	StatusCode      *int
	ResponseHeaders *http.Header `gorm:"serializer:json"`
	ResponseBody    *string
	RelatedWsUrl    *string
	Mark            *string `gorm:"index"`
	CreatedAt       *time.Time
}

func (request *HttpRequest) Print() {
	res, _ := json.Marshal(request)

	log.Info(string(res))
}
