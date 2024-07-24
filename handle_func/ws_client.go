package handle_func

import (
	"github.com/gorilla/websocket"
	"log"
	"net/http"
	"time"
)

type WsClient struct {
	Url          string
	ReadChannel  chan []byte
	WriteChannel chan []byte
	Client       *websocket.Conn
	Ready        bool
}

func NewWsClient(url string, requestHeader http.Header) (*WsClient, error) {
	log.Printf("new client init to %s \n", url)
	c, _, err := websocket.DefaultDialer.Dial(url, requestHeader)
	readChannel := make(chan []byte)
	writeChannel := make(chan []byte)
	if err != nil {
		log.Println("dial:", err)
		return &WsClient{}, err
	}
	wsClient := WsClient{
		Url:          url,
		ReadChannel:  readChannel,
		WriteChannel: writeChannel,
		Client:       c,
		Ready:        true,
	}

	go func() { // receive from remote server and send it to user
		for {
			if !wsClient.Ready {
				close(wsClient.ReadChannel)
				break
			}
			mt, message, err := c.ReadMessage()
			log.Printf("receive remote server : %s, type: %v ,and ready to send it to user \n", message, mt)
			if mt != -1 && len(message) > 0 && wsClient.Ready { // no frame
				readChannel <- message // send it to remote server
			}

			if err != nil {
				log.Println("ws client read err:", err)
				return
			}
			time.Sleep(1)
		}
	}()

	go func() {
		for {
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
