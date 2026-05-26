package main

import (
	"shop-lister/RabbitMQ"
	//_ "shop-lister/comment/init"
)

func main() {
	rabbitmq := RabbitMQ.NewRabbitMQSimple(RabbitMQ.ADDORDER)
	rabbitmq.ConsumeSimple()
}
