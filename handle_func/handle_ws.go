package handle_func

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
	"math/rand"
	"mockServer/db"
	"net/url"
	"time"
)

var (
	up = websocket.Upgrader{}
	//proxyUrl = "wss://stream-testnet.bybit.com/v5/public/spot"
	//lastMId   = make(map[string]int64)
	//lastMTime = make(map[string]time.Time)
)

var letterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")

func RandStringRunes(n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = letterRunes[rand.Intn(len(letterRunes))]
	}
	return string(b)
}

func SaveMsg(cId string, url *url.URL, fromClient bool, msg map[string]interface{}) {
	sUrl := url.String()
	err := db.Conn.Create(&db.WsMessage{
		ConnId:     &cId,
		Url:        &sUrl,
		FromClient: &fromClient,
		WsMessage:  &msg,
	}).Error

	if err != nil {
		fmt.Printf("ws  %s  save error %v \n", cId, err)
	}
}

func MakeWebSocketTransmit(remoteAddress string) func(c echo.Context) error {
	return func(c echo.Context) error {
		var (
			cId    = RandStringRunes(24)
			err    error
			oUrl   *url.URL
			client *WsClient
		)
		oUrl, err = CreateUrl(remoteAddress, c.Request().URL)
		client, err = NewWsClient(oUrl.String())
		if err != nil {
			c.Logger().Error("ws client connect to target server failed, ", err)
			return err
		}
		fmt.Printf("ws conn %s init \n", cId)

		ws, err := up.Upgrade(c.Response(), c.Request(), nil)
		if err != nil {
			fmt.Printf("ws  %s  create error %v \n", cId, err)
			return err
		}

		SaveMsg(cId, oUrl, true, map[string]interface{}{
			"message": "hello",
		})

		defer func(ws *websocket.Conn) {

			defer func() {
				close(client.ReadChannel)
				close(client.WriteChannel)
			}()

			err = client.Client.Close()
			if err != nil {
				c.Logger().Error(err)
			}

			err := ws.Close()
			if err != nil {
				c.Logger().Error(err)
			}

		}(ws)

		go func() { // recv from remote server and send it to ws client
			for {
				// Write
				var msg map[string]interface{}
				bMsg, ok := <-client.ReadChannel
				if !ok {
					return
				}
				c.Logger().Debugf("proxy server recv from remote server,msg %s", string(bMsg))

				err = json.Unmarshal(bMsg, &msg)
				if err != nil || len(bMsg) == 0 {
					c.Logger().Error(bMsg)
					c.Logger().Error(err)
				} else {
					SaveMsg(cId, oUrl, false, msg)
					err = ws.WriteMessage(websocket.TextMessage, bMsg)
					if err != nil {
						c.Logger().Error(err)
						return
					}
				}
				time.Sleep(1)
			}
		}()

		for {
			// Read
			var msg map[string]interface{}
			mt, bMsg, err := ws.ReadMessage()
			if err != nil {
				c.Logger().Error(err)
				return nil
			}

			c.Logger().Debugf("proxy server recv from user ,msg %s, type %v ", string(bMsg), mt)
			if mt != -1 && len(bMsg) > 0 {
				err = json.Unmarshal(bMsg, &msg)
				if err != nil {
					c.Logger().Error(err)
				} else {
					SaveMsg(cId, oUrl, true, msg)
				}
			}
			client.WriteChannel <- bMsg
		}
	}

}
