package Daily_order_generation

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"taxi25k/common/RabbitMq/PushOrder"
	"taxi25k/common/WebSocket"
	"taxi25k/common/config"
	"taxi25k/common/models"
	"time"
)

var Ones sync.Once

func PushDailyOrderSummary() {
	//初始化RebbitMQ
	PushOrder.InitRabbitMQ()
	defer PushOrder.CloseRabbitMQ()
	// 2. 启动WebSocket管理器
	go WebSocket.Hub.Run()
	//3.启动MQ消费者(接收订单消息推给WebSocket)
	go PushOrder.StartOrderConsumer()

	yesterday := time.Now().Add(-24 * time.Hour)
	startTime := yesterday
	endTime := time.Now()
	//uid := pkg.GetUid()
	uid := 1
	FindOrder := models.Order{}
	list := FindOrder.FindOrderScheduled(config.DB, int64(uid), startTime, endTime)
	fmt.Println("该用户今日订单:")
	fmt.Println(list)
	jsonData, _ := json.Marshal(list)
	RabbitMq := PushOrder.OrderMsg{
		UserID:  strconv.Itoa(int(uid)),
		Title:   "application/json",
		Content: string(jsonData),
	}
	PushOrder.SendOrderToMQ(RabbitMq)
	//启动WebSocket接口
	Ones.Do(func() {
		http.HandleFunc("/ws", WebSocket.WebSocketHandler)
		fmt.Println("服务启动成功:WebSocket地址:ws://localhost:8081/ws")
		fmt.Println(http.ListenAndServe(":8081", nil))
	})

}
