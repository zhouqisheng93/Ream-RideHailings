//go:build remind
// +build remind

package main

import (
	_ "taxi25k/common/init"
	"taxi25k/RabbitMQ/RabbitMQ"
)

func main() {
	rabbitmq := RabbitMQ.NewRabbitMQSimple(RabbitMQ.RemindQueueName)
	rabbitmq.RemindConsume()
}
