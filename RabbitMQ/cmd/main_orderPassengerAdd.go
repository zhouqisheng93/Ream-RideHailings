//go:build orderpassenger
// +build orderpassenger

package main

import (
	"taxi25k/RabbitMQ/RabbitMQ"
	_ "taxi25k/common/init"
)

func main() {
	rabbitmq := RabbitMQ.NewRabbitMQSimple(RabbitMQ.OrderPassengerAdd)
	rabbitmq.OrderPassengerAddConsume()
}
