package WebSocket

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"log"
	"net/http"
	"sync"
	"taxi25k/common/config"
)

// WebSocket 升级器
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

//全局用户连接管理

type HubStruct struct {
	UserConnections map[string]*websocket.Conn
	lock            sync.RWMutex
}

var Hub = HubStruct{
	UserConnections: make(map[string]*websocket.Conn),
}

// 注册用户WebSocket
func (h *HubStruct) Register(userID string, conn *websocket.Conn) {
	h.lock.Lock()
	defer h.lock.Unlock()
	h.UserConnections[userID] = conn
}

// 取消注册
func (h *HubStruct) UnRegister(userID string) {
	h.lock.Lock()
	defer h.lock.Unlock()
	delete(h.UserConnections, userID)
}

type UserXin struct {
	UserID  string `json:"user_id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// webSocket连接入口
func WebSocketHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		fmt.Println("未获取用户id")
		return
	}
	//升级为WebSockKet
	coon, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	//注册用户
	Hub.Register(userID, coon)
	log.Printf("用户%s已连接", userID)

	//断开时清理
	defer func() {
		Hub.UnRegister(userID)
		_ = coon.Close()
		log.Printf("用户%s已断开连接", userID)
	}()

	//保持连接
	for {
		if _, _, err := coon.ReadMessage(); err != nil {
			break
		}
	}
}

// 给指定用户发消息
func SendToUserByWebSocket(userID, title, content string) {
	Hub.lock.RLock()
	conn, ok := Hub.UserConnections[userID]
	Hub.lock.RUnlock()
	key := fmt.Sprintf("WebSocket%v", userID)
	data := UserXin{
		UserID:  userID,
		Title:   title,
		Content: content,
	}
	if !ok {
		log.Printf("用户%s不在线,消息暂存", userID)

		userXin, _ := json.Marshal(data)
		config.RDB.Set(config.Ctx, key, userXin, 0)
		return
	}
	fmt.Printf("用户在线%v-消息标题%v-发送内容%v", userID, title, content)
	fmt.Println("=========================================")

	Rdata, err := config.RDB.Get(config.Ctx, key).Result()
	json.Unmarshal([]byte(Rdata), &data)
	msg, err := json.Marshal(map[string]string{
		"title":   data.Title,
		"content": data.Content,
	})
	if err != nil {
		log.Printf("json序列化失败:%v", err)
		return
	}
	err = conn.WriteMessage(websocket.TextMessage, msg)
	if err != nil {
		log.Printf("推送消息失败，用户离线：%v", err)
		// 异步协程去删连接（避免锁嵌套）
		go func(uid string) {
			Hub.lock.Lock()
			defer Hub.lock.Unlock()
			delete(Hub.UserConnections, uid)
		}(userID)
		_ = conn.Close()
	} else {
		log.Printf("推送成功,用户:%s", userID)
	}
}

func (h *HubStruct) Run() {
	select {}
}
