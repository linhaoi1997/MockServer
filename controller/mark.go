package controller

import (
	"errors"
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"mockServer/db"
)

type RequestMarkBody struct {
	Proto        string `json:"proto" validate:"required,oneof=HTTP WS"`
	Url          string `json:"url" validate:"required_if=Proto WS"`
	Mark         string `json:"mark" validate:"required_if=Proto WS"`
	Host         string `json:"host" validate:"required_if=Proto HTTP"`
	Path         string `json:"path" validate:"required_if=Proto HTTP"`
	HttpId       int    `json:"http_id" validate:"required_if=Proto HTTP"`
	MessageIds   []int  `json:"message_ids" validate:"required_if=Proto WS"`
	RelatedWsUrl string `json:"related_ws_url"`
	KeyWord      string `json:"key_word"`
}

func (r *RequestMarkBody) Validate() error {
	validate := validator.New()
	return validate.Struct(r)
}

func Mark(c echo.Context) error {
	rb := new(RequestMarkBody)
	err := c.Bind(rb)
	if err != nil {
		return err
	}
	err = rb.Validate()
	if err != nil {
		return err
	}

	if rb.Proto == "HTTP" { // http just set mark
		result := new(db.HttpRequest)
		err = db.Conn.Model(&db.HttpRequest{}).
			Where("host = ? and path = ? and id = ?", rb.Host, rb.Path, rb.HttpId).Last(&result).Error
		if err != nil {
			return err
		}

		result.Mark = &rb.Mark
		if &rb.RelatedWsUrl != nil {
			result.RelatedWsUrl = &rb.RelatedWsUrl
		}
		db.Conn.Save(result)
	} else if rb.Proto == "WS" { // Ws set ws messages mark
		results := new([]*db.WsMessage)

		err = db.Conn.Model(&db.WsMessage{}).
			Where("url = ? and id in (?)", rb.Url, rb.MessageIds).Find(&results).Error
		c.Logger().Infof("results %v", *results)
		if err != nil {
			return err
		}

		for _, result := range *results {
			result.Mark = &rb.Mark
			if &rb.RelatedWsUrl != nil {
				result.RelatedWsUrl = &rb.RelatedWsUrl
			}
			if &rb.KeyWord != nil && *result.FromClient == true {
				result.KeyWord = &rb.KeyWord
			}
		}

		db.Conn.Save(results)
	}

	return c.String(200, `{"result":"success"}`)
}

type GetMarkBody struct {
	Proto string `query:"proto" validate:"required,oneof=HTTP WS"`
	Host  string `query:"host" validate:"required_if=Proto HTTP"`
	Path  string `query:"path" validate:"required_if=Proto HTTP"`
	Url   string `query:"url" validate:"required_if=Proto WS"`
	Mark  string `query:"mark" validate:"required"`
}

func (r *GetMarkBody) Validate() error {
	validate := validator.New()
	return validate.Struct(r)
}

func GetMark(c echo.Context) error {
	rb := new(GetMarkBody)
	err := c.Bind(rb)
	if err != nil {
		return err
	}

	err = rb.Validate()
	if err != nil {
		return err
	}

	if rb.Proto == "HTTP" { // http just set mark
		results := new([]db.HttpRequest)
		err = db.Conn.Model(&db.HttpRequest{}).
			Where("host = ? and path = ? and mark = ?", rb.Host, rb.Path, rb.Mark).Find(results).Error
		if err != nil {
			return err
		}
		return c.JSON(200, results)
	} else if rb.Proto == "WS" { // Ws set ws messages mark
		results := new([]db.WsMessage)
		err = db.Conn.Model(&db.WsMessage{}).
			Where("url = ? and mark = ?", rb.Url, rb.Mark).Find(results).Error
		if err != nil {
			return err
		}
		return c.JSON(200, results)
	}

	return errors.New("unknown error")
}
