package controller

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"mockServer/db"
	"time"
)

type RequestGetWsMessageRequest struct {
	//ID              int `json:"id" validate:"required,oneof=HTTP WS"`
	ID           *int       `query:"id"`
	Url          *string    `query:"url"`
	ConnId       *string    `query:"conn_id"`
	Path         *string    `query:"path"`
	FromClient   *bool      `query:"from_client"`
	RelatedWsUrl *string    `query:"related_ws_url"`
	Mark         *string    `query:"mark"`
	KeyWord      *string    `query:"key_word"` // 通过key word标注client 端的消息类型
	CreatedAt    *time.Time `query:"created_at"`
}

func GetWsMessage(c echo.Context) error {
	rb := new(RequestGetWsMessageRequest)
	//fmt.Println(echo.QueryParamsBinder(c))
	err := c.Bind(rb)
	fmt.Print(rb)
	if err != nil {
		return err
	}
	query := db.Conn.Model(&db.WsMessage{})
	//query = query.Select("id", "url", "host", "path", "method", "related_ws_url", "mark", "created_at")

	if rb.ID != nil {
		query = query.Where("id = ?", rb.ID)
	}
	if rb.Url != nil {
		query = query.Where("url = ?", rb.Url)
	}
	if rb.ConnId != nil {
		query = query.Where("conn_id = ?", rb.ConnId)
	}
	if rb.Path != nil {
		query = query.Where("path = ?", rb.Path)
	}
	if rb.FromClient != nil {
		query = query.Where("from_client = ?", rb.FromClient)
	}
	if rb.RelatedWsUrl != nil {
		query = query.Where("related_ws_url = ?", rb.RelatedWsUrl)
	}
	if rb.Mark != nil {
		query = query.Where("mark = ?", rb.Mark)
	}
	if rb.KeyWord != nil {
		query = query.Where("key_word = ?", rb.KeyWord)
	}
	if rb.CreatedAt != nil {
		query = query.Where("created_at >= ?", rb.CreatedAt)
	}
	results := new([]*db.WsMessage)

	err = query.Find(&results).Error
	if err != nil {
		return err
	}

	return c.JSON(200, results)
}
