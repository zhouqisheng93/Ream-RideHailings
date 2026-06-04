package PushOrder

import (
	"encoding/json"
	"taxi25k/common/WebSocket"

	"github.com/streadway/amqp"

	"log"
)

var conn *amqp.Connection
var channel *amqp.Channel

const QueueName = "order_daily_push"

// 订单消息结构
type OrderMsg struct {
	UserID  string `json:"user_id"` // 推送给哪个用户
	Title   string `json:"title"`
	Content string `json:"content"`
}

// 初始化RabbitMQ
func InitRabbitMQ() {
	var err error
	conn, err = amqp.Dial("amqp://2310A:2310A@115.190.243.4:5672/2310A")
	if err != nil {
		log.Fatalf("MQ连接失败：%v", err)
	}
	channel, err = conn.Channel()
	if err != nil {
		log.Fatalf("MQ通道失败：%v", err)
	}
	_, err = channel.QueueDeclare(
		QueueName, true, false, false, false, nil,
	)
	if err != nil {
		log.Fatalf("队列声明失败：%v", err)
	}
}

// 发送订单消息到MQ
func SendOrderToMQ(msg OrderMsg) {
	body, _ := json.Marshal(msg)
	err := channel.Publish(
		"", QueueName, false, false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
		},
	)
	if err != nil {
		log.Printf("发送失败：%v", err)
	}
}

// 消费订单消息 → 通过WebSocket推给用户
func StartOrderConsumer() {
	msgs, err := channel.Consume(
		QueueName, "", true, false, false, false, nil,
	)
	if err != nil {
		log.Fatalf("消费者启动失败：%v", err)
	}

	log.Println(" MQ订单消费者已启动")

	for d := range msgs {
		var msg OrderMsg
		if err := json.Unmarshal(d.Body, &msg); err != nil {
			continue
		}

		// 推送给对应用户
		log.Printf("准备给用户%s推送消息", msg.UserID)
		WebSocket.SendToUserByWebSocket(msg.UserID, msg.Title, msg.Content)
		log.Printf(" 已推送站内信：用户=%s, 标题=%s", msg.UserID, msg.Title)
	}
}

func CloseRabbitMQ() {
	_ = channel.Close()
	_ = conn.Close()
}
