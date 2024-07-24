package handle_func

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
	"math/rand"
	"mockServer/db"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

var (
	up    = websocket.Upgrader{}
	wsMap = make(map[string]map[string]*Channel)
	//proxyUrl = "wss://stream-testnet.bybit.com/v5/public/spot"
	//lastMId   = make(map[string]int64)
	//lastMTime = make(map[string]time.Time)
)

var letterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")

func CloseConn(remoteAddress string) {
	chanMap, ok := wsMap[remoteAddress]
	if ok == false {
		log.Errorf("not found active channel for %s", remoteAddress)
		return
	} else {
		for _, v := range chanMap {
			v.wsClient.Ready = false
			v.Close()
			err := v.wsConn.Close()
			if err != nil {
				return
			}
		}
		wsMap[remoteAddress] = make(map[string]*Channel)
	}
}

func SendMsgToChannel(remoteAddress string, msg string, cId string) {
	chanMap, ok := wsMap[remoteAddress]
	if ok == false {
		log.Errorf("not found active channel for %s", remoteAddress)
	}
	if cId == "" {
		for _, channel := range chanMap {
			channel.Send([]byte(msg))
		}
	} else {
		channel, ok := wsMap[remoteAddress][cId]
		if ok == false {
			log.Errorf("not found active channel for %s cId %s", remoteAddress, cId)
		}
		channel.Send([]byte(msg))
	}
}

func AddChannel(remoteAddress string, connId string, channel *Channel) {
	_, ok := wsMap[remoteAddress]
	if ok == false {
		wsMap[remoteAddress] = make(map[string]*Channel)
	}

	_, ok = wsMap[remoteAddress][connId]
	if ok == true {
		log.Errorf("same connId channel for %s", connId)
	}

	wsMap[remoteAddress][connId] = channel
}

func DeleteChannel(remoteAddress string, connId string) {
	_, ok := wsMap[remoteAddress]
	if ok == false {
		log.Errorf("not found channel for %s", remoteAddress)
		return
	}

	_, ok = wsMap[remoteAddress][connId]
	if ok == false {
		log.Errorf("not found connId channel for %s", connId)
		return
	}

	delete(wsMap[remoteAddress], connId)
}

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

func ContainsString(slice []string, val string) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}

func MakeWebSocketTransmit(remoteAddress string) func(c echo.Context) error {
	return func(c echo.Context) error {
		var (
			cId         = RandStringRunes(24)
			err         error
			oUrl        *url.URL
			client      *WsClient
			readChannel *Channel
		)
		oUrl, err = CreateUrl(remoteAddress, c.Request().URL)

		newWsHeader := make(http.Header)
		defaultHeaderKeys := []string{"Upgrade", "Connection", "Sec-Websocket-Key", "Sec-Websocket-Version", "Sec-Websocket-Extensions", "Sec-Websocket-Protocol"}
		for k, v := range c.Request().Header {
			if !ContainsString(defaultHeaderKeys, k) {
				newWsHeader[k] = v
			}
		}
		c.Logger().Infof("new header %v", newWsHeader)
		client, err = NewWsClient(oUrl.String(), newWsHeader)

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

		readChannel = NewChannelFromChan(client.ReadChannel, ws, client)
		AddChannel(remoteAddress, cId, readChannel)

		defer func(ws *websocket.Conn) {

			defer func() {
				//readChannel.Close()
				//close(client.ReadChannel)
				close(client.WriteChannel)
				DeleteChannel(remoteAddress, cId)
				err := client.Client.Close()
				if err != nil {
					fmt.Printf("close remote ws  error %v \n", err)
					return
				}
			}()
			c.Logger().Infof("ws %s  close", cId)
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
				c.Logger().Debugf("proxy server recv from remote server or self define,msg %s", string(bMsg))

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
				//time.Sleep(time.Millisecond) // 可以去掉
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

type WsReplaceReqParams struct {
	RemoteAddress string                                       `json:"remote_address"`
	ReplaceParams map[string]map[string]map[string]interface{} `json:"replace_params"` // {"mark1":{"keyword1":{"key1":"value1"}}}
}

type MarkConfig struct {
	Mark              string
	KeyWord           string
	ReplaceParams     map[string]map[string]interface{}
	ClientMessage     string
	ServerMessages    []string
	ServerKeyWordList []string
}

func MakeWebSocketReplaceFromHistory(req WsReplaceReqParams) (func(c echo.Context) error, error) {
	// 查找所有相关联mark
	results := new([]db.WsMessage)
	err := db.Conn.Model(&db.WsMessage{}).Distinct("id", "mark", "ws_message", "key_word").
		Where("url = ? and from_client = TRUE and mark is not null", req.RemoteAddress).Find(&results).Error

	if err != nil {
		return nil, err
	}

	if len(*results) == 0 {
		return nil, errors.New(fmt.Sprintf("%s not found records", req.RemoteAddress))
	}

	markConfigs := make([]MarkConfig, 0)

	for _, result := range *results {
		// 拿出所有client发送的消息对应的返回消息(mark相同)
		serverMses := new([]db.WsMessage)
		err = db.Conn.Model(&db.WsMessage{}).
			Where("url = ? and from_client = false and mark = ?", req.RemoteAddress, result.Mark).
			Find(&serverMses).Error

		if err != nil {
			return nil, err
		}

		if len(*results) == 0 {
			return nil, errors.New(fmt.Sprintf("%s not found mark(%s)'s response", req.RemoteAddress, *result.Mark))
		}

		serverMsgList := make([]string, 0)
		serverKeyWordList := make([]string, 0)
		for _, serverMsg := range *serverMses {
			var formatBytes []byte
			formatBytes, err = json.Marshal(*serverMsg.WsMessage)
			if err != nil {
				return nil, err
			}
			formatMsg := string(formatBytes)
			serverMsgList = append(serverMsgList, formatMsg)
			if serverMsg.KeyWord != nil {
				serverKeyWordList = append(serverKeyWordList, *serverMsg.KeyWord)
			} else {
				serverKeyWordList = append(serverKeyWordList, "")
			}
		}

		var clientMsgBytes []byte
		clientMsgBytes, err = json.Marshal(*result.WsMessage)
		if err != nil {
			return nil, err
		}
		clientMsg := string(clientMsgBytes)

		markConfigs = append(markConfigs, MarkConfig{
			Mark:              *result.Mark,
			KeyWord:           *result.KeyWord,
			ReplaceParams:     req.ReplaceParams[*result.Mark],
			ClientMessage:     clientMsg,
			ServerMessages:    serverMsgList,
			ServerKeyWordList: serverKeyWordList,
		})
	}
	// 按照顺序匹配，防止同时存在 order order_update的情况
	sort.Slice(markConfigs, func(i, j int) bool {
		return len(markConfigs[i].KeyWord) < len(markConfigs[j].KeyWord)
	})

	fmt.Printf("get configs:\n")
	for _, markConfig := range markConfigs {
		fmt.Println(markConfig.KeyWord)
	}

	return func(c echo.Context) error {
		var (
			cId         = RandStringRunes(24)
			err         error
			readChannel = NewChannel()
		)
		AddChannel(req.RemoteAddress, cId, readChannel)

		ws, err := up.Upgrade(c.Response(), c.Request(), nil)
		if err != nil {
			fmt.Printf("ws  %s  create error %v \n", cId, err)
			return err
		}

		defer func(ws *websocket.Conn) {
			err := ws.Close()
			readChannel.Close()
			DeleteChannel(req.RemoteAddress, cId)
			if err != nil {
				c.Logger().Error(err)
			}
		}(ws)

		go func() { // for self define msg
			for {
				// Write
				bMsg, ok := <-readChannel.C
				if !ok {
					return
				}
				c.Logger().Debugf("server recv from self define,msg %s", string(bMsg))

				err = ws.WriteMessage(websocket.TextMessage, bMsg)
				if err != nil {
					c.Logger().Error(err)
					return
				}
			}
		}()

		for {
			// Read
			mt, bMsg, err := ws.ReadMessage()
			if err != nil {
				c.Logger().Error(err)
				return nil
			}

			msg := string(bMsg)
			envParams := make(map[string]interface{})
			envParams["req_params"] = msg
			c.Logger().Debugf("proxy server recv from user ,msg %s, type %v ", msg, mt)
			if mt != -1 && len(bMsg) > 0 {

				if err != nil {
					c.Logger().Error(err)
				} else {
					findMark := false
					for _, markConfig := range markConfigs {
						if strings.Contains(msg, markConfig.KeyWord) {
							findMark = true
							c.Logger().Debugf("match keyword %s", markConfig.KeyWord)
							for index, formatMsg := range markConfig.ServerMessages {
								// replace 根据数据replace
								replaceParams, _ := markConfig.ReplaceParams[markConfig.ServerKeyWordList[index]]

								// change msg value
								if replaceParams != nil && len(replaceParams) > 0 {
									formatMsg, err = setJsonValue(formatMsg, &replaceParams, envParams)
								}
								err := ws.WriteMessage(websocket.TextMessage, []byte(formatMsg))
								if err != nil {
									c.Logger().Error(err)
								}
							}
							break
						}
					}
					if findMark == false {
						errMsg := fmt.Sprintf("unknown msg %s", msg)
						c.Logger().Error(errMsg)
						err := ws.WriteMessage(websocket.TextMessage, []byte(errMsg))
						if err != nil {
							c.Logger().Error(err)
						}
					}

				}
			}
		}
	}, nil

}
