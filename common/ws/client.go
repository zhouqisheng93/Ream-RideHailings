package ws

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// ============================================================
// WebSocket 连接升级器
// ============================================================

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 4096,
	// 允许跨域（开发环境），生产环境应更严格
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Upgrade 将 HTTP 连接升级为 WebSocket
func Upgrade(w http.ResponseWriter, r *http.Request) (*websocket.Conn, error) {
	return upgrader.Upgrade(w, r, nil)
}

// ============================================================
// Client 单个 WebSocket 客户端
// ============================================================

const (
	// 心跳参数
	pingInterval = 15 * time.Second // 服务端发送 ping 间隔
	pongWait     = 20 * time.Second // 等待 pong 超时
	writeTimeout = 10 * time.Second // 写超时
	maxMsgSize   = 4096             // 最大消息体
	readBufSize  = 1024             // 读缓冲
	writeBufSize = 10               // 写缓冲队列

	// 消息补发窗口（保留最近N条）
	replayWindowSize = 200
)

type Client struct {
	Conn          *websocket.Conn
	UserId        int
	Role          int
	Send          chan []byte  // 发送队列
	Subscriptions map[int]bool // 订阅的订单ID集合
	hub           *Hub
	mu            sync.Mutex
	lastPongUnix  int64
	closed        int32
}

// NewClient 创建 WebSocket 客户端实例
func NewClient(conn *websocket.Conn, userId, role int, hub *Hub) *Client {
	conn.SetReadLimit(maxMsgSize)
	return &Client{
		Conn:          conn,
		UserId:        userId,
		Role:          role,
		Send:          make(chan []byte, writeBufSize),
		Subscriptions: make(map[int]bool),
		hub:           hub,
		lastPongUnix:  time.Now().UnixNano(),
	}
}

// ReadPump 读协程：接收客户端消息（订阅/取消订阅/心跳）
func (c *Client) ReadPump() {
	defer func() {
		c.hub.Unregister(c)
		c.Close()
	}()

	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(pongWait))
		atomic.StoreInt64(&c.lastPongUnix, time.Now().UnixNano())
		return nil
	})

	for {
		_, msgBytes, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("[WS] 读异常 userId=%d: %v", c.UserId, err)
			}
			break
		}

		var msg WSMessage
		if err := json.Unmarshal(msgBytes, &msg); err != nil {
			c.Send <- marshalSimple(MsgError, "消息格式错误")
			continue
		}

		switch msg.Type {
		case MsgSubscribe:
			if msg.OrderId > 0 {
				c.Subscribe(msg.OrderId)
				subPayload, _ := json.Marshal(SubAckPayload{OrderId: msg.OrderId, Msg: "订阅成功"})
				ack, _ := json.Marshal(WSMessage{
					Type:    MsgSubAck,
					OrderId: msg.OrderId,
					Payload: subPayload,
				})
				c.Send <- ack
			}

		case MsgUnsubscribe:
			if msg.OrderId > 0 {
				c.Unsubscribe(msg.OrderId)
			}

		case MsgPong:
			atomic.StoreInt64(&c.lastPongUnix, time.Now().UnixNano())

		case MsgReplay:
			c.hub.ReplayMessages(c, msg.LastSeq)

		default:
			c.Send <- marshalSimple(MsgError, msg.Type)
		}
	}
}

// WritePump 写协程：推送消息 + 心跳保活
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingInterval)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.Conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				log.Printf("[WS] 写异常 userId=%d: %v", c.UserId, err)
				return
			}

		case <-ticker.C:
			// 心跳检测：超时未收到 pong 则断开
			if time.Now().UnixNano()-atomic.LoadInt64(&c.lastPongUnix) > int64(pongWait) {
				log.Printf("[WS] 心跳超时 userId=%d", c.UserId)
				return
			}
			c.Conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("[WS] Ping失败 userId=%d: %v", c.UserId, err)
				return
			}
		}
	}
}

// Subscribe 订阅订单
func (c *Client) Subscribe(orderId int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Subscriptions[orderId] = true
	c.hub.AddSubscriber(orderId, c)
	log.Printf("[WS] userId=%d 订阅 orderId=%d", c.UserId, orderId)
}

// Unsubscribe 取消订阅
func (c *Client) Unsubscribe(orderId int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.Subscriptions, orderId)
	c.hub.RemoveSubscriber(orderId, c)
	log.Printf("[WS] userId=%d 取消订阅 orderId=%d", c.UserId, orderId)
}

// Close 关闭客户端连接
func (c *Client) Close() {
	if atomic.CompareAndSwapInt32(&c.closed, 0, 1) {
		close(c.Send)
		c.Conn.Close()
	}
}

// IsAlive 检查客户端是否存活
func (c *Client) IsAlive() bool {
	return atomic.LoadInt32(&c.closed) == 0 &&
		time.Now().UnixNano()-atomic.LoadInt64(&c.lastPongUnix) < int64(pongWait)
}
