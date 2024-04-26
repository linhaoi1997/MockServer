package controller

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"mockServer/db"
	"time"
)

type RequestGetHttpRequest struct {
	//ID              int `json:"id" validate:"required,oneof=HTTP WS"`
	ID           *int       `query:"id"`
	Url          *string    `query:"url"`
	Host         *string    `query:"host"`
	Path         *string    `query:"path"`
	Method       *string    `query:"method"`
	RelatedWsUrl *string    `query:"related_ws_url"`
	Mark         *string    `query:"mark"`
	CreatedAt    *time.Time `query:"created_at"`
}

func GetHttpRequest(c echo.Context) error {
	rb := new(RequestGetHttpRequest)
	//fmt.Println(echo.QueryParamsBinder(c))
	err := c.Bind(rb)
	fmt.Print(rb)
	if err != nil {
		return err
	}
	query := db.Conn.Model(&db.HttpRequest{})
	//query = query.Select("id", "url", "host", "path", "method", "related_ws_url", "mark", "created_at")

	if rb.ID != nil {
		query = query.Where("id = ?", rb.ID)
	}
	if rb.Url != nil {
		query = query.Where("url = ?", rb.Url)
	}
	if rb.Host != nil {
		query = query.Where("host = ?", rb.Host)
	}
	if rb.Path != nil {
		query = query.Where("path = ?", rb.Path)
	}
	if rb.Method != nil {
		query = query.Where("method = ?", rb.Method)
	}
	if rb.RelatedWsUrl != nil {
		query = query.Where("related_ws_url = ?", rb.RelatedWsUrl)
	}
	if rb.Mark != nil {
		query = query.Where("mark = ?", rb.Mark)
	}
	if rb.CreatedAt != nil {
		query = query.Where("created_at >= ?", rb.CreatedAt)
	}
	results := new([]*db.HttpRequest)

	err = query.Find(&results).Error
	if err != nil {
		return err
	}

	return c.JSON(200, results)
}
