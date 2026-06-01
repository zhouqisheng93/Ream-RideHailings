package main

import (
	"log"

	_ "taxi25k/common/init"
	"taxi25k/remind_srv/service"
)

func main() {
	log.Println("[提醒服务] 启动...")

	scanner := service.NewRemindScanner()
	scanner.Start()

	// 阻塞主协程
	select {}
}
