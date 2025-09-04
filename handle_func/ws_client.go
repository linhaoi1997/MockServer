package handle_func

import (
	"github.com/gorilla/websocket"
	log "github.com/sirupsen/logrus"
	"net/http"
	"time"
)

type WsClient struct {
	Url          string
	ReadChannel  chan []byte
	WriteChannel chan []byte
	Client       *websocket.Conn
	Ready        bool
	doneChannel  *chan struct{}
}

func (c *WsClient) Close() {

	c.Ready = false
	err := c.Client.Close()
	if err != nil {
		log.Println("ws client close err:", err)
		return
	}
	log.Println("ws client close")
}

func NewWsClient(url string, requestHeader http.Header, readChannel chan []byte, writeChannel chan []byte,
	doneChannel *chan struct{}) (*WsClient, error) {
	log.Printf("new client init to %s \n", url)
	c, _, err := websocket.DefaultDialer.Dial(url, requestHeader)
	if err != nil {
		log.Println("dial:", err)
		return &WsClient{}, err
	}
	wsClient := WsClient{
		Url:          url,
		ReadChannel:  readChannel,  // receive from remote server and send it to user
		WriteChannel: writeChannel, // receive from user and send it to remoteServer
		Client:       c,
		Ready:        true,
		doneChannel:  doneChannel,
	}

	go func() { // receive from remote server and send it to user
		defer close(wsClient.ReadChannel) // 发送端关闭
		for {

			mt, message, err := c.ReadMessage()
			if err != nil {
				log.Println("ws client read err:", err)
				return
			}

			log.Printf("receive remote server : %s, type: %v ,and ready to send it to user \n", message, mt)
			if mt != -1 && len(message) > 0 && wsClient.Ready { // no frame
				select {
				case <-*wsClient.doneChannel:
					log.Info("Sender: Received shutdown signal. Exiting safely.")
					return
				case wsClient.ReadChannel <- message: // 向数据 channel 发送数据
				}
			}

			time.Sleep(1)
		}
	}()

	go func() { // receive from user and send it to remoteServer
		for {
			if !wsClient.Ready {
				return
			}

			t, ok := <-writeChannel
			if !ok {
				return
			}
			log.Printf("recv user send : %s, ready send it to remote server \n", t)
			err := c.WriteMessage(websocket.TextMessage, t)
			if err != nil {
				log.Println("ws client write err:", err)
				return
			}
		}
	}()

	return &wsClient, err
}
