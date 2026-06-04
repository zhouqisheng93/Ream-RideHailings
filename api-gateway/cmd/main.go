package main

import (
	"log"
	"taxi25k/api-gateway/monitor"
	"taxi25k/api-gateway/router"
	_ "taxi25k/common/init"
	"taxi25k/common/srv_client"
	"taxi25k/common/ws"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化 WebSocket Hub
	ws.InitHub()


	srv_client.GrpcInit()

	cfg := monitor.DefaultConfig()
	cfg.Pprof.Username = "admin"
	cfg.Pprof.Password = "change-me"
	monitor.Init(monitor.DefaultConfig())

	r := gin.Default()

	router.Router(r)
	if err := r.Run(":8000"); err != nil {
		log.Fatalf("服务启动失败")
	}
}
