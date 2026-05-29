package main

import (
	_ "taxi25k/common/init"
	"taxi25k/rabbitmq/RabbitMQ"
)

func main() {
	rabbitmq := RabbitMQ.NewRabbitMQSimple(RabbitMQ.OrderPassengerAdd)
	rabbitmq.OrderPassengerAddConsume()
}
