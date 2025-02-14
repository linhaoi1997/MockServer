package handle_func

import (
	"encoding/json"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
	log "github.com/sirupsen/logrus"
	"net/url"
)

type WsServer struct {
	wsConn        *websocket.Conn
	connId        *string
	remoteAddress *string
	originUrl     *url.URL
	closed        bool
	readChannel   *chan []byte
	writeChannel  *chan []byte
}

func (server *WsServer) Run(c echo.Context) error {

	defer func(ws *websocket.Conn) {

		defer func() {
			//if server.closed == false {
			ManageWsMap.DeleteServer(server)
			//}
		}()

		log.Infof("ws %s  close", *server.connId)

		//err := ws.Close()
		//if err != nil {
		//	log.Error(err)
		//}

	}(server.wsConn)

	go func() { // recv from remote server and send it to ws client
		for {
			if server.closed {
				close(*server.writeChannel) // 发送端来关闭channel，接收端避免操作channel
				return
			}
			// Write
			var msg map[string]interface{}
			bMsg, ok := <-*server.readChannel
			if !ok {
				return
			}
			log.Debugf("proxy server recv from remote server or self define,msg %s", string(bMsg))

			err := json.Unmarshal(bMsg, &msg)
			if err != nil || len(bMsg) == 0 {
				log.Error(bMsg)
				log.Error(err)
			} else {
				SaveMsg(*server.connId, server.originUrl, false, msg)
				err = server.wsConn.WriteMessage(websocket.TextMessage, bMsg)
				if err != nil {
					log.Error(err)
					return
				}
			}
			//time.Sleep(time.Millisecond) // 可以去掉
		}
	}()

	for { // recv from user and send it to remote server
		if server.closed {
			return nil
		}

		var msg map[string]interface{}
		mt, bMsg, err := server.wsConn.ReadMessage()
		if err != nil {
			log.Error(err)
			return nil
		}

		log.Debugf("proxy server recv from user ,msg %s, type %v ", string(bMsg), mt)
		if mt != -1 && len(bMsg) > 0 {
			err = json.Unmarshal(bMsg, &msg)
			if err != nil {
				log.Error(err)
			} else {
				SaveMsg(*server.connId, server.originUrl, false, msg)
			}
		}
		*server.writeChannel <- bMsg
	}

}

func NewWsServer(wsConn *websocket.Conn, connId *string, remoteAddress *string, originUrl *url.URL, readChannel *chan []byte, writeChannel *chan []byte) *WsServer {
	server := WsServer{
		wsConn:        wsConn,
		connId:        connId,
		remoteAddress: remoteAddress,
		originUrl:     originUrl,
		closed:        false,
		readChannel:   readChannel,
		writeChannel:  writeChannel,
	}
	ManageWsMap.AddServer(&server)
	return &server
}

type WsMap struct {
	wsMap map[string]map[string]*WsServer
}

func (m *WsMap) AllConnections() map[string][]string {
	results := make(map[string][]string)
	for remoteAddress, conns := range m.wsMap {
		if results[remoteAddress] == nil {
			results[remoteAddress] = make([]string, 0)
		}
		for _, conn := range conns {
			results[remoteAddress] = append(results[remoteAddress], *conn.connId)
		}

	}
	return results
}

func (m *WsMap) FindConn(remoteAddress string, connId string) []*WsServer {
	servers := make([]*WsServer, 4)
	chanMap, ok := m.wsMap[remoteAddress]
	if ok == false {
		log.Errorf("not found active channel for %s", remoteAddress)
	}
	if connId == "" {
		for _, channel := range chanMap {
			servers = append(servers, channel)
		}
	} else {
		channel, ok := chanMap[connId]
		if ok == false {
			log.Errorf("not found active channel for %s cId %s", remoteAddress, connId)
			return servers
		}
		servers = append(servers, channel)
	}
	return servers
}

func (m *WsMap) CloseConn(remoteAddress string, connId string) {
	servers := m.FindConn(remoteAddress, connId)
	for _, server := range servers {
		if server != nil {
			m.DeleteServer(server)
		}
	}
}

func (m *WsMap) SendMsgToChannel(remoteAddress string, msg string, cId string) {
	servers := m.FindConn(remoteAddress, cId)
	for _, server := range servers {
		if server != nil {
			*server.readChannel <- []byte(msg)
		}
	}
}

func (m *WsMap) AddServer(server *WsServer) {
	_, ok := m.wsMap[*server.remoteAddress]
	if ok == false {
		m.wsMap[*server.remoteAddress] = make(map[string]*WsServer)
	}

	m.wsMap[*server.remoteAddress][*server.connId] = server
}

func (m *WsMap) DeleteServer(server *WsServer) {
	_, ok := m.wsMap[*server.remoteAddress]
	if ok == false {
		log.Errorf("not found channel for %s", *server.remoteAddress)
		return
	}

	_, ok = m.wsMap[*server.remoteAddress][*server.connId]
	if ok == false {
		log.Errorf("not found connId channel for %s", *server.connId)
		return
	} else {
		server.closed = true
		err := server.wsConn.Close()
		if err != nil {
			return
		}
		delete(m.wsMap[*server.remoteAddress], *server.connId)
	}
}
