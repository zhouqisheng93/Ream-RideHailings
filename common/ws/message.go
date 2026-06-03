package ws

import (
	"encoding/json"
	"sync"
	"time"
)

// ============================================================
// WebSocket 消息协议（JSON over WebSocket）
// ============================================================

// MsgType 消息类型
const (
	// --- 客户端 → 服务端 ---
	MsgSubscribe   = "subscribe"   // 订阅订单
	MsgUnsubscribe = "unsubscribe" // 取消订阅
	MsgPong        = "pong"        // 心跳响应
	MsgReplay      = "replay"      // 请求消息补发

	// --- 服务端 → 客户端 ---
	MsgLocationUpdate = "location_update" // 司机位置增量
	MsgOrderStatus    = "order_status"    // 订单进度状态
	MsgPing           = "ping"            // 心跳请求
	MsgSubAck         = "sub_ack"         // 订阅确认
	MsgReplayBatch    = "replay_batch"    // 消息补发批量
	MsgError          = "error"           // 错误消息
)

// WSMessage 通用 WebSocket 消息结构
type WSMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`

	// 订阅/取消订阅
	OrderId int    `json:"order_id,omitempty"`
	Role    string `json:"role,omitempty"`

	// 消息补发
	LastSeq int64 `json:"last_seq,omitempty"`

	// 消息序号（服务端下发）
	Seq int64 `json:"seq,omitempty"`
	Ts  int64 `json:"ts,omitempty"`
}

// LocationUpdatePayload 位置增量推送给订阅端
type LocationUpdatePayload struct {
	OrderId   int     `json:"order_id"`
	DriverId  int     `json:"driver_id"`
	Longitude float64 `json:"lng"`
	Latitude  float64 `json:"lat"`
	Speed     float64 `json:"speed"`
	Direction float64 `json:"direction"`
	Accuracy  float64 `json:"accuracy,omitempty"`
	Status    string  `json:"status,omitempty"` // pickup / en_route / arrived
}

// OrderStatusPayload 订单状态变更推送给订阅端
type OrderStatusPayload struct {
	OrderId   int    `json:"order_id"`
	Status    int    `json:"status"`     // 订单状态码
	StatusMsg string `json:"status_msg"` // 状态描述
	DriverId  int    `json:"driver_id,omitempty"`
	CarNo     string `json:"car_no,omitempty"`
	EstimateTime int `json:"estimate_time,omitempty"` // 预计到达时间(秒)
}

// SubAckPayload 订阅确认
type SubAckPayload struct {
	OrderId int    `json:"order_id"`
	Msg     string `json:"msg"`
}

// MsgRecord 带序号的消息记录（用于补发）
type MsgRecord struct {
	Seq  int64       `json:"seq"`
	Ts   int64       `json:"ts"`
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

// ============================================================
// 消息序号生成器（单调递增）
// ============================================================

var (
	globalSeq   int64
	globalSeqMu sync.Mutex
)

func nextSeq() int64 {
	globalSeqMu.Lock()
	defer globalSeqMu.Unlock()
	globalSeq++
	return globalSeq
}

// ============================================================
// 序列化辅助
// ============================================================

func marshalMsg(msgType string, orderId int, payload interface{}, seq int64) ([]byte, error) {
	ts := time.Now().UnixMilli()
	p, _ := json.Marshal(payload)
	return json.Marshal(WSMessage{
		Type:    msgType,
		OrderId: orderId,
		Seq:     seq,
		Ts:      ts,
		Payload: p,
	})
}

func marshalSimple(msgType, msg string) []byte {
	data, _ := json.Marshal(WSMessage{
		Type: msgType,
		Payload: func() json.RawMessage {
			m := map[string]string{"msg": msg}
			b, _ := json.Marshal(m)
			return b
		}(),
	})
	return data
}
