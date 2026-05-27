package RabbitMQ

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"taxi25k/common/config"
	"taxi25k/common/models"
	"time"

	"github.com/streadway/amqp"
)

// 连接信息amqp://kuteng:kuteng@127.0.0.1:5672/kuteng这个信息是固定不变的amqp://事固定参数后面两个是用户名密码ip地址端口号Virtual Host
const MQURL = "amqp://2310A:2310A@115.190.243.4:5672/2310A"
const OrderPassengerAdd = "2310A_order_passenger_add"

// rabbitMQ结构体
type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	//队列名称
	QueueName string
	//交换机名称
	Exchange string
	//bind Key 名称
	Key string
	//连接信息
	Mqurl string
}

// 创建结构体实例
func NewRabbitMQ(queueName string, exchange string, key string) *RabbitMQ {
	return &RabbitMQ{QueueName: queueName, Exchange: exchange, Key: key, Mqurl: MQURL}
}

// 断开channel 和 connection
func (r *RabbitMQ) Destory() {
	r.channel.Close()
	r.conn.Close()
}

// 错误处理函数
func (r *RabbitMQ) failOnErr(err error, message string) {
	if err != nil {
		log.Fatalf("%s:%s", message, err)
		panic(fmt.Sprintf("%s:%s", message, err))
	}
}

// 创建简单模式下RabbitMQ实例
func NewRabbitMQSimple(queueName string) *RabbitMQ {
	//创建RabbitMQ实例
	rabbitmq := NewRabbitMQ(queueName, "", "")
	var err error
	//获取connection
	rabbitmq.conn, err = amqp.Dial(rabbitmq.Mqurl)
	rabbitmq.failOnErr(err, "failed to connect rabb"+
		"itmq!")
	//获取channel
	rabbitmq.channel, err = rabbitmq.conn.Channel()
	rabbitmq.failOnErr(err, "failed to open a channel")
	return rabbitmq
}

// 直接模式队列生产
func (r *RabbitMQ) PublishSimple(message string) {
	//1.申请队列，如果队列不存在会自动创建，存在则跳过创建
	_, err := r.channel.QueueDeclare(
		r.QueueName,
		//是否持久化
		false,
		//是否自动删除
		false,
		//是否具有排他性
		false,
		//是否阻塞处理
		false,
		//额外的属性
		nil,
	)
	if err != nil {
		fmt.Println(err)
	}
	//调用channel 发送消息到队列中
	r.channel.Publish(
		r.Exchange,
		r.QueueName,
		//如果为true，根据自身exchange类型和routekey规则无法找到符合条件的队列会把消息返还给发送者
		false,
		//如果为true，当exchange发送消息到队列后发现队列上没有消费者，则会把消息返还给发送者
		false,
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(message),
		})
}

// simple 模式下消费者
func (r *RabbitMQ) OrderPassengerAddConsume() {
	//1.申请队列，如果队列不存在会自动创建，存在则跳过创建
	q, err := r.channel.QueueDeclare(
		r.QueueName,
		//是否持久化
		false,
		//是否自动删除
		false,
		//是否具有排他性
		false,
		//是否阻塞处理
		false,
		//额外的属性
		nil,
	)
	if err != nil {
		fmt.Println(err)
	}

	//接收消息
	msgs, err := r.channel.Consume(
		q.Name, // queue
		//用来区分多个消费者
		"", // consumer
		//是否自动应答
		true, // auto-ack
		//是否独有
		false, // exclusive
		//设置为true，表示 不能将同一个Conenction中生产者发送的消息传递给这个Connection中 的消费者
		false, // no-local
		//列是否阻塞
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		fmt.Println(err)
	}

	forever := make(chan bool)
	//启用协程处理消息
	go func() {
		for d := range msgs {
			//消息逻辑处理，可以自行设计逻辑
			log.Printf("Received a message: %s", d.Body)
			var msg models.OrderCartDate
			err = json.Unmarshal(d.Body, &msg)
			if err != nil {
				log.Printf("解析订单失败:%v", err)
				// 解析失败，消息无法恢复，拒绝并丢弃
				_ = d.Reject(false)
				continue
			}

			err = config.DB.Create(&msg).Error
			if err != nil {
				log.Printf("站内信保存失败: %v", err)
				// 入库失败，可重试，Nack让消息重回队列
				_ = d.Nack(false, true)
				continue
			}
			log.Println("站内信保存成功")

			// 调用TCP服务
			err = Tcp(string(d.Body))
			if err != nil {
				log.Printf("调用TCP推送司机失败: %v", err)
				// TCP推送失败，可重试，Nack让消息重回队列
				_ = d.Nack(false, true)
				continue
			}

			// 所有步骤成功，确认消息
			_ = d.Ack(false)

		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever

}

func Tcp(msg string) error {
	//conn, err := net.Dial("tcp", "127.0.0.1:20000")
	//if err != nil {
	//	fmt.Println("err :", err)
	//	return
	//}
	//defer conn.Close()               // 关闭连接
	//_, err = conn.Write([]byte(msg)) // 发送数据
	//if err != nil {
	//	return
	//}

	// 连接超时设置为3秒
	conn, err := net.DialTimeout("tcp", "127.0.0.1:20000", 3*time.Second)
	if err != nil {
		return fmt.Errorf("dial tcp failed: %w", err)
	}
	defer conn.Close()

	// 写入超时设置为3秒
	_ = conn.SetWriteDeadline(time.Now().Add(3 * time.Second))

	data := []byte(msg)
	n, err := conn.Write(data)
	if err != nil {
		return fmt.Errorf("write to tcp failed: %w", err)
	}
	if n != len(data) {
		return fmt.Errorf("write incomplete, wrote %d bytes, want %d", n, len(data))
	}

	return nil
}
