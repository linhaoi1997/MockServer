package handle_func

import (
	"encoding/json"
	"github.com/gorilla/websocket"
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
	doneChannel   chan struct{}
}

func (server *WsServer) SendMsgToUser(msg string) {
	select {
	case <-server.doneChannel:
		log.Info("Sender: Received shutdown signal. Exiting safely.")
		return
	case *server.readChannel <- []byte(msg): // 向数据 channel 发送数据
		return
	}
}

func (server *WsServer) Run() error {

	defer func(ws *websocket.Conn) {

		defer func() {
			ManageWsMap.DeleteServer(server)
		}()

		log.Infof("ws %s  close", *server.connId)

	}(server.wsConn)

	go func() { // recv from remote server and send it to ws client
		for {
			if server.closed {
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
	doneCh := make(chan struct{})
	server := WsServer{
		wsConn:        wsConn,
		connId:        connId,
		remoteAddress: remoteAddress,
		originUrl:     originUrl,
		closed:        false,
		readChannel:   readChannel,
		writeChannel:  writeChannel,
		doneChannel:   doneCh,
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
			server.SendMsgToUser(msg)
		}
	}
}

func (m *WsMap) AddServer(server *WsServer) {
	mu.Lock()
	_, ok := m.wsMap[*server.remoteAddress]
	if ok == false {
		m.wsMap[*server.remoteAddress] = make(map[string]*WsServer)
	}

	m.wsMap[*server.remoteAddress][*server.connId] = server
	mu.Unlock()
}

func (m *WsMap) DeleteServer(server *WsServer) {
	mu.Lock()
	_, ok := m.wsMap[*server.remoteAddress]
	if ok == false {
		log.Errorf("not found channel for %s", *server.remoteAddress)
		mu.Unlock()
		return
	}

	_, ok = m.wsMap[*server.remoteAddress][*server.connId]
	if ok == false {
		log.Errorf("not found connId channel for %s", *server.connId)
		mu.Unlock()
		return
	} else {
		log.Infof("close connId channel for %s", *server.connId)
		server.closed = true
		close(server.doneChannel)
		//close(*server.readChannel) 不在接收端关闭
		close(*server.writeChannel)
		delete(m.wsMap[*server.remoteAddress], *server.connId)
		mu.Unlock()
		err := server.wsConn.Close()
		if err != nil {
			return
		}
	}
}
