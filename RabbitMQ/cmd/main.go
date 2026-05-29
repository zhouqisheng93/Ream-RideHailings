package main

import (
	"taxi25k/RabbitMQ"
	//_ "shop-lister/comment/init"
)

func main() {
	rabbitmq := RabbitMQ.NewRabbitMQSimple(RabbitMQ.ADDORDER)
	rabbitmq.ConsumeSimple()
}
