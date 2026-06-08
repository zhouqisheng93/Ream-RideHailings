package RabbitMQ

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"
)

// RemindQueueName 提醒消息队列名称
const RemindQueueName = "2310A_remind_queue"

// RemindMessage 提醒消息结构（与服务层对应）
type RemindMessage struct {
	DriverID    int    `json:"driver_id"`
	DriverPhone string `json:"driver_phone"`
	DriverName  string `json:"driver_name"`
	PlateNo     string `json:"plate_no"`
	CarBrand    string `json:"car_brand"`
	CarModel    string `json:"car_model"`
	RemindType  string `json:"remind_type"` // inspection / insurance
	ExpireDate  string `json:"expire_date"`
	DaysLeft    int    `json:"days_left"`
	Message     string `json:"message"`
	CreatedAt   int64  `json:"created_at"`
}

// RemindConsume 启动提醒消息消费者
// 消费提醒队列消息，通过 TCP 推送或在控制台输出
func (r *RabbitMQ) RemindConsume() {
	q, err := r.channel.QueueDeclare(
		RemindQueueName, false, false, false, false, nil)
	if err != nil {
		fmt.Println(err)
	}

	msgs, err := r.channel.Consume(
		q.Name, "", true, false, false, false, nil)
	if err != nil {
		fmt.Println(err)
	}

	go func() {
		expiryThreshold := int64(24 * 3600 * 1000)
		for d := range msgs {
			log.Printf("[提醒消费者] 收到提醒消息: %s", d.Body)

			var msg RemindMessage
			if err := json.Unmarshal(d.Body, &msg); err != nil {
				log.Printf("[提醒消费者] 解析提醒消息失败: %v", err)
				continue
			}

			// 1. 控制台输出提醒
			log.Printf("[提醒] %s | 司机[%d]%s 车牌[%s] %s",
				msg.RemindType, msg.DriverID, msg.DriverName, msg.PlateNo, msg.Message)

			// 2. TCP 推送到司机端（如果消息未过期）
			if time.Now().UnixMilli()-msg.CreatedAt < expiryThreshold {
				pushData, _ := json.Marshal(map[string]interface{}{
					"type":    "remind",
					"subtype": msg.RemindType,
					"data":    msg,
				})
				if err := remindTcp(string(pushData)); err != nil {
					log.Printf("[提醒消费者] TCP推送失败: %v", err)
				}
			}
		}
	}()

	log.Printf("[提醒消费者] 已启动，等待提醒消息...")
	select {}
}

// remindTcp TCP 推送提醒消息到司机端
func remindTcp(msg string) error {
	conn, err := net.DialTimeout("tcp", "127.0.0.1:20000", 3*time.Second)
	if err != nil {
		return fmt.Errorf("tcp连接失败: %w", err)
	}
	defer conn.Close()

	_ = conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	data := []byte(msg)
	n, err := conn.Write(data)
	if err != nil {
		return fmt.Errorf("tcp写入失败: %w", err)
	}
	if n != len(data) {
		return fmt.Errorf("tcp写入不完整: %d/%d", n, len(data))
	}
	return nil
}
