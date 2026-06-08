package ws

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"taxi25k/common/config"
)

// ============================================================
// Hub 中央连接管理器
// - 维护全部 WebSocket 连接
// - 管理订单与订阅者的多对多映射
// - 消息广播 + 序列号归档（补发用）
// - 监听 Redis Pub/Sub 获取司机位置变更
// ============================================================

// Redis 频道常量
const (
	ChannelLocationUpdate = "channel:ws:location_update"
	ChannelOrderStatus    = "channel:ws:order_status"
)

// replayBatchPayload 消息补发批量结构（替代 map 减少 GC）
type replayBatchPayload struct {
	Messages []MsgRecord `json:"messages"`
	Count    int         `json:"count"`
}

type Hub struct {
	// 全部客户端：userId → *Client（支持同一用户多端连接）
	clients map[int]map[*Client]bool

	// 订单订阅映射：orderId → 订阅者集合
	orderSubs map[int]map[*Client]bool

	// 注册/注销通道
	register   chan *Client
	unregister chan *Client

	// 消息归档环形缓冲（最多 replayWindowSize 条）
	msgArchive []MsgRecord
	archiveMu  sync.RWMutex

	mu    sync.RWMutex
	stopCh chan struct{}
}

// NewHub 创建 Hub 实例并启动后台协程
func NewHub() *Hub {
	h := &Hub{
		clients:    make(map[int]map[*Client]bool),
		orderSubs:  make(map[int]map[*Client]bool),
		register:   make(chan *Client, 64),
		unregister: make(chan *Client, 64),
		msgArchive: make([]MsgRecord, 0, replayWindowSize),
		stopCh:     make(chan struct{}),
	}
	go h.run()
	// 启动位置数据 Redis Pub/Sub 监听
	go h.listenLocationUpdates()
	// 启动订单状态 Redis Pub/Sub 监听
	go h.listenOrderStatus()
	return h
}

// run 主事件循环
func (h *Hub) run() {
	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			if h.clients[c.UserId] == nil {
				h.clients[c.UserId] = make(map[*Client]bool)
			}
			h.clients[c.UserId][c] = true
			h.mu.Unlock()
			log.Printf("[Hub] 客户端上线 userId=%d, 当前在线=%d", c.UserId, h.countClients())

		case c := <-h.unregister:
			h.mu.Lock()
			// 从 user 索引移除
			if clients, ok := h.clients[c.UserId]; ok {
				delete(clients, c)
				if len(clients) == 0 {
					delete(h.clients, c.UserId)
				}
			}
			// 从所有订阅中移除
			for orderId := range c.Subscriptions {
				if subs, ok := h.orderSubs[orderId]; ok {
					delete(subs, c)
					if len(subs) == 0 {
						delete(h.orderSubs, orderId)
					}
				}
			}
			h.mu.Unlock()
			log.Printf("[Hub] 客户端下线 userId=%d, 当前在线=%d", c.UserId, h.countClients())

		case <-h.stopCh:
			log.Println("[Hub] 停止服务")
			return
		}
	}
}

// ============================================================
// 客户端管理
// ============================================================

func (h *Hub) Register(c *Client) {
	h.register <- c
}

func (h *Hub) Unregister(c *Client) {
	h.unregister <- c
}

// ============================================================
// 订阅管理
// ============================================================

func (h *Hub) AddSubscriber(orderId int, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.orderSubs[orderId] == nil {
		h.orderSubs[orderId] = make(map[*Client]bool)
	}
	h.orderSubs[orderId][c] = true
}

func (h *Hub) RemoveSubscriber(orderId int, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if subs, ok := h.orderSubs[orderId]; ok {
		delete(subs, c)
		if len(subs) == 0 {
			delete(h.orderSubs, orderId)
		}
	}
}

// ============================================================
// 消息广播 + 归档
// ============================================================

// BroadcastLocation 向订单的所有订阅者广播位置更新
func (h *Hub) BroadcastLocation(orderId int, data LocationUpdatePayload) {
	msgType := MsgLocationUpdate
	seq := nextSeq()
	dataBytes, _ := json.Marshal(data)

	h.archiveMessage(msgType, orderId, seq, dataBytes)
	h.broadcastToOrder(orderId, msgType, seq, dataBytes)
}

// BroadcastOrderStatus 向订单的所有订阅者广播订单状态变更
func (h *Hub) BroadcastOrderStatus(orderId int, data OrderStatusPayload) {
	msgType := MsgOrderStatus
	seq := nextSeq()
	dataBytes, _ := json.Marshal(data)

	h.archiveMessage(msgType, orderId, seq, dataBytes)
	h.broadcastToOrder(orderId, msgType, seq, dataBytes)
}

// broadcastToOrder 向关注某订单的所有客户端广播消息
func (h *Hub) broadcastToOrder(orderId int, msgType string, seq int64, data []byte) {
	h.mu.RLock()
	subs, ok := h.orderSubs[orderId]
	if !ok {
		h.mu.RUnlock()
		return
	}
	// 复制一份客户端列表，避免长时间持锁
	clients := make([]*Client, 0, len(subs))
	for c := range subs {
		clients = append(clients, c)
	}
	h.mu.RUnlock()

	msgBytes, err := marshalMsg(msgType, orderId, data, seq)
	if err != nil {
		return
	}

	for _, c := range clients {
		if c.IsAlive() {
			select {
			case c.Send <- msgBytes:
			default:
				log.Printf("[Hub] 客户端写缓冲已满 userId=%d, 丢弃一条消息", c.UserId)
			}
		}
	}
}

// archiveMessage 将消息计入环形归档（最多 replayWindowSize 条）
func (h *Hub) archiveMessage(msgType string, orderId int, seq int64, data []byte) {
	h.archiveMu.Lock()
	defer h.archiveMu.Unlock()

	record := MsgRecord{
		Seq:  seq,
		Ts:   time.Now().UnixMilli(),
		Type: msgType,
		Data: data,
	}

	if len(h.msgArchive) >= replayWindowSize {
		// 移除最旧的一半
		h.msgArchive = h.msgArchive[replayWindowSize/2:]
	}
	h.msgArchive = append(h.msgArchive, record)
}

// ============================================================
// 消息补发
// ============================================================

// ReplayMessages 向客户端补发 lastSeq 之后的所有消息
func (h *Hub) ReplayMessages(c *Client, lastSeq int64) {
	h.archiveMu.RLock()
	defer h.archiveMu.RUnlock()

	var batch []MsgRecord
	for _, r := range h.msgArchive {
		if r.Seq > lastSeq {
			batch = append(batch, r)
		}
	}

	if len(batch) == 0 {
		return
	}

	// 最多补发50条，防止一次性发送过多
	if len(batch) > 50 {
		batch = batch[len(batch)-50:]
	}

	payloadBytes, _ := json.Marshal(replayBatchPayload{
		Messages: batch,
		Count:    len(batch),
	})
	replayMsg, _ := json.Marshal(WSMessage{
		Type:    MsgReplayBatch,
		Payload: payloadBytes,
	})

	select {
	case c.Send <- replayMsg:
	default:
	}
}

// ============================================================
// 统计/监控
// ============================================================

func (h *Hub) countClients() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	count := 0
	for _, cs := range h.clients {
		count += len(cs)
	}
	return count
}

// GetOnlineCount 获取当前在线连接数（对外接口）
func (h *Hub) GetOnlineCount() int {
	return h.countClients()
}

// SubscriberCount 获取某订单的订阅者数量
func (h *Hub) SubscriberCount(orderId int) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.orderSubs[orderId])
}

// ============================================================
// Redis Pub/Sub 监听
// ============================================================

// listenPubSub 通用 Redis Pub/Sub 监听器（减少代码重复）
func (h *Hub) listenPubSub(channel string, handler func([]byte)) {
	ctx := context.Background()
	pubsub := config.RDB.Subscribe(ctx, channel)
	defer pubsub.Close()

	ch := pubsub.Channel()
	for {
		select {
		case <-h.stopCh:
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			handler([]byte(msg.Payload))
		}
	}
}

// listenLocationUpdates 订阅 Redis Pub/Sub，接收位置变更通知
func (h *Hub) listenLocationUpdates() {
	h.listenPubSub(ChannelLocationUpdate, func(data []byte) {
		var payload LocationUpdatePayload
		if err := json.Unmarshal(data, &payload); err != nil {
			log.Printf("[Hub] 位置消息解析失败: %v", err)
			return
		}
		h.BroadcastLocation(payload.OrderId, payload)
	})
}

// listenOrderStatus 订阅 Redis Pub/Sub，接收订单状态变更通知
func (h *Hub) listenOrderStatus() {
	h.listenPubSub(ChannelOrderStatus, func(data []byte) {
		var payload OrderStatusPayload
		if err := json.Unmarshal(data, &payload); err != nil {
			log.Printf("[Hub] 订单状态消息解析失败: %v", err)
			return
		}
		h.BroadcastOrderStatus(payload.OrderId, payload)
	})
}

// ============================================================
// 外部推送入口（供 HTTP Handler / gRPC 回调使用）
// ============================================================

// PublishLocation 外部推送位置更新（发布到 Redis Pub/Sub）
func PublishLocation(payload LocationUpdatePayload) error {
	data, _ := json.Marshal(payload)
	return config.RDB.Publish(context.Background(), ChannelLocationUpdate, string(data)).Err()
}

// PublishOrderStatus 外部推送订单状态（发布到 Redis Pub/Sub）
func PublishOrderStatus(payload OrderStatusPayload) error {
	data, _ := json.Marshal(payload)
	return config.RDB.Publish(context.Background(), ChannelOrderStatus, string(data)).Err()
}

// ============================================================
// 全局 Hub 单例
// ============================================================

var GlobalHub *Hub

// InitHub 初始化全局 Hub（在 main.go 中调用）
func InitHub() {
	GlobalHub = NewHub()
}
