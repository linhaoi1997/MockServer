package handle_func

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
	log "github.com/sirupsen/logrus"
	"sync"

	//"github.com/labstack/gommon/log"
	"math/rand"
	"mockServer/db"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

var (
	up          = websocket.Upgrader{}
	ManageWsMap = WsMap{
		wsMap: make(map[string]map[string]*WsServer),
	}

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
	if !Config.SaveRequest {
		return
	}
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
			cId          = RandStringRunes(24)
			err          error
			oUrl         *url.URL
			readChannel  = make(chan []byte) // to user
			writeChannel = make(chan []byte) // from user
		)

		oUrl, err = CreateUrl(remoteAddress, c.Request().URL)

		newWsHeader := make(http.Header)
		defaultHeaderKeys := []string{"Upgrade", "Connection", "Sec-Websocket-Key", "Sec-Websocket-Version", "Sec-Websocket-Extensions", "Sec-Websocket-Protocol"}
		for k, v := range c.Request().Header {
			if !ContainsString(defaultHeaderKeys, k) {
				newWsHeader[k] = v
			}
		}
		log.Infof("new header %v", newWsHeader)
		client, err := NewWsClient(oUrl.String(), newWsHeader, readChannel, writeChannel) // client 暂时不需要操作，需要操作再指定出来

		if err != nil {
			log.Error("ws client connect to target server failed, ", err)
			return err
		}
		log.Infof("ws conn %s init \n", cId)

		ws, err := up.Upgrade(c.Response(), c.Request(), nil)
		if err != nil {
			fmt.Printf("ws  %s  create error %v \n", cId, err)
			return err
		}

		server := NewWsServer(ws, &cId, &remoteAddress, oUrl, &readChannel, &writeChannel)

		err = server.Run(c)
		client.Close() // close proxy client
		return err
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
	err := db.Conn.Model(&db.WsMessage{}).Distinct("id", "mark", "ws_message", "key_word"). //todo： bug key word is wrong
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
			cId = RandStringRunes(24)
			err error
			//readChannel = NewChannel()
		)
		//AddChannel(req.RemoteAddress, cId, readChannel)

		ws, err := up.Upgrade(c.Response(), c.Request(), nil)

		readChannel, writeChannel := make(chan []byte), make(chan []byte)
		server := NewWsServer(ws, &cId, &req.RemoteAddress, nil, &readChannel, &writeChannel)
		ManageWsMap.AddServer(server)

		if err != nil {
			fmt.Printf("ws  %s  create error %v \n", cId, err)
			return err
		}

		defer func(ws *websocket.Conn) {
			ManageWsMap.DeleteServer(server)
			//err := ws.Close()
			//readChannel.Close()
			//DeleteChannel(req.RemoteAddress, cId)
			//if err != nil {
			//	log.Error(err)
			//}
		}(ws)

		go func() { // for self define msg
			for {
				// Write
				bMsg, ok := <-readChannel
				if !ok {
					return
				}
				log.Debugf("server recv from self define,msg %s", string(bMsg))

				err = ws.WriteMessage(websocket.TextMessage, bMsg)
				if err != nil {
					log.Error(err)
					return
				}
			}
		}()

		for {
			// Read
			mt, bMsg, err := ws.ReadMessage()
			if err != nil {
				log.Error(err)
				return nil
			}

			msg := string(bMsg)
			envParams := make(map[string]interface{})
			envParams["req_params"] = msg
			envParams["conn_id"] = cId

			log.Debugf("proxy server recv from user ,msg %s, type %v ", msg, mt)
			if mt != -1 && len(bMsg) > 0 {

				if err != nil {
					log.Error(err)
				} else {
					findMark := false
					for _, markConfig := range markConfigs {
						if strings.Contains(msg, markConfig.KeyWord) {
							findMark = true
							log.Debugf("match keyword %s", markConfig.KeyWord)
							for index, formatMsg := range markConfig.ServerMessages {
								// replace 根据数据replace
								replaceParams, _ := markConfig.ReplaceParams[markConfig.ServerKeyWordList[index]]

								// change msg value
								if replaceParams != nil && len(replaceParams) > 0 {
									formatMsg, err = setJsonValue(formatMsg, &replaceParams, envParams)
								}
								err := ws.WriteMessage(websocket.TextMessage, []byte(formatMsg))
								if err != nil {
									log.Error(err)
								}
							}
							break
						}
					}
					if findMark == false {
						errMsg := fmt.Sprintf("unknown msg %s", msg)
						log.Error(errMsg)
						err := ws.WriteMessage(websocket.TextMessage, []byte(errMsg))
						if err != nil {
							log.Error(err)
						}
					}

				}
			}
		}
	}, nil

}

var mu sync.Mutex
var WsMockConfig = make(map[string][]db.MockWsParams) // 应该做一下并发管理

func DeleteWsMockConfig(remoteAddress string) {
	mu.Lock()
	WsMockConfig[remoteAddress] = make([]db.MockWsParams, 0)
	ManageWsMap.CloseConn(remoteAddress, "")
	mu.Unlock()
}

type SendMessage struct {
	SendUrl  string
	SendData string
	Cid      string
}

func MakeWsMock(req *db.MockWsParams) func(c echo.Context) error {

	mu.Lock()
	hasKey := false
	for index, wsParams := range WsMockConfig[req.Url] { // 判断是否存在相同key word，存在则覆盖
		if wsParams.KeyWord == req.KeyWord {
			hasKey = true
			WsMockConfig[req.Url][index] = *req
		}
	}
	if !hasKey {
		WsMockConfig[req.Url] = append(WsMockConfig[req.Url], *req)
	}
	mu.Unlock()

	return func(c echo.Context) error {
		var (
			cId = RandStringRunes(24)
		)

		ws, err := up.Upgrade(c.Response(), c.Request(), nil)

		readChannel, writeChannel := make(chan []byte), make(chan []byte)
		server := NewWsServer(ws, &cId, &req.Url, nil, &readChannel, &writeChannel)
		ManageWsMap.AddServer(server)

		if err != nil {
			fmt.Printf("ws  %s  create error %v \n", cId, err)
			return err
		}

		defer func(ws *websocket.Conn) {
			ManageWsMap.DeleteServer(server)
		}(ws)

		go func() { // for self define msg
			for {
				// Write
				bMsg, ok := <-readChannel
				if !ok {
					return
				}
				log.Debugf("server recv from self define,msg %s", string(bMsg))

				err = ws.WriteMessage(websocket.TextMessage, bMsg)
				if err != nil {
					log.Error(err)
					return
				}
			}
		}()

		for {
			// Read
			mt, bMsg, err := ws.ReadMessage()
			if err != nil {
				log.Error(err)
				return nil
			}

			msg := string(bMsg)
			envParams := make(map[string]interface{})
			envParams["req_params"] = msg
			envParams["conn_id"] = cId

			log.Debugf("proxy server recv from user ,msg %s, type %v ", msg, mt)
			if mt != -1 && len(bMsg) > 0 {
				if err != nil {
					log.Error(err)
				} else {
					findMark := false
					mu.Lock()
					messages := make([]SendMessage, 0)
					for _, wsParams := range WsMockConfig[req.Url] { // 研究一下发送消息的顺序问题
						if strings.Contains(msg, wsParams.KeyWord) {
							findMark = true
							log.Debugf("match keyword %s", wsParams.KeyWord)

							for _, wsMessage := range wsParams.WsMessages {
								if wsMessage.ReplaceParams != nil {
									wsMessage.Data, err = setJsonValue(wsMessage.Data, convertReplaceParam(wsMessage.ReplaceParams), envParams)
									if err != nil {
										log.Error(err)
									}
								}
								if wsMessage.BroadCast { // url相同则认为只是本连接请求
									messages = append(messages, SendMessage{
										SendUrl:  wsMessage.Url,
										SendData: wsMessage.Data,
										Cid:      "",
									})
								} else {
									messages = append(messages, SendMessage{
										SendUrl:  wsMessage.Url,
										SendData: wsMessage.Data,
										Cid:      cId,
									})
								}
							}
							break
						}
					}
					IntTradeId += 10
					mu.Unlock()
					for _, message := range messages {
						ManageWsMap.SendMsgToChannel(message.SendUrl, message.SendData, message.Cid)
					}
					if findMark == false {
						errMsg := fmt.Sprintf("unknown msg %s", msg)
						log.Error(errMsg)
						err := ws.WriteMessage(websocket.TextMessage, []byte(errMsg))
						if err != nil {
							log.Error(err)
						}
					}
				}
			}
		}
	}
}
