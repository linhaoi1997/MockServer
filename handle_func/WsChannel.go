package handle_func

import (
	"github.com/gorilla/websocket"
	"sync"
)

type Channel struct {
	C        chan []byte
	closed   bool
	mut      sync.Mutex
	wsConn   *websocket.Conn
	wsClient *WsClient
}

func NewChannelFromChan(channel chan []byte, ws *websocket.Conn, client *WsClient) *Channel {
	return &Channel{
		C:        channel,
		closed:   false,
		mut:      sync.Mutex{},
		wsConn:   ws,
		wsClient: client,
	}
}

func NewChannel() *Channel {
	return NewChannelSize(0)
}

func NewChannelSize(size int) *Channel {
	return &Channel{
		C:      make(chan []byte, size),
		closed: false,
		mut:    sync.Mutex{},
	}
}

func (c *Channel) Close() {
	c.mut.Lock()
	defer c.mut.Unlock()
	if !c.closed {
		close(c.C)
		c.closed = true
	}
}

func (c *Channel) Send(msg []byte) bool {
	if c.closed {
		return false
	} else {
		c.C <- msg // 是否需要用锁？
		return true
	}
}

func (c *Channel) IsClosed() bool {
	c.mut.Lock()
	defer c.mut.Unlock()
	return c.closed
}
