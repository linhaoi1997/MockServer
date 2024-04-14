package test

import (
	"fmt"
	"mockServer/db"
	"testing"
)

func TestCreate(t *testing.T) {
	var (
		cId = "abc"
		url = "http://www.baidu.com"
		fc  = false
	)
	msg := db.WsMessage{
		ConnId:     &cId,
		Url:        &url,
		FromClient: &fc,
	}
	result := db.Conn.Create(&msg)
	fmt.Println(result.RowsAffected)

}

func TestGetAll(t *testing.T) {
	var wsMessages []db.WsMessage
	db.Conn.Find(&wsMessages)
	for i, msg := range wsMessages {
		fmt.Println(i, *msg.Url, *msg.ConnId, *msg.FromClient, msg.WsMessage)
		if msg.WsMessage != nil {
			fmt.Println(msg.WsMessage)
		}
	}
}

func TestGetAllHttpRequest(t *testing.T) {
	fmt.Println("test start")
	var httpRequests []db.HttpRequest
	db.Conn.Find(&httpRequests)
	for _, req := range httpRequests {
		req.Print()
	}
}

func TestGetHttpRequestMethod(t *testing.T) {
	result := new(db.HttpRequest)
	err := db.Conn.Model(&db.HttpRequest{}).
		Where("host = ? and path = ?", "api-testnet.bybit.com", "/v5/market/time").Last(&result).Error
	if err != nil {
		fmt.Println(err)
	}

	result.Print()
}

func TestGetAllWsMessages(t *testing.T) {
	fmt.Println("test start")
	var httpRequests []db.WsMessage
	db.Conn.Find(&httpRequests)
	for _, req := range httpRequests {
		req.Print()
	}
}
