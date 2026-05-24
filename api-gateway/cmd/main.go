package main

import (
	"log"
	"taxi25k/api-gateway/router"
	_ "taxi25k/common/init"
	"taxi25k/common/srv_client"

	"github.com/gin-gonic/gin"
)

func main() {
	srv_client.GrpcInit()
	r := gin.Default()
	router.Router(r)
	if err := r.Run(":8000"); err != nil {
		log.Fatalf("服务启动失败")
	}
}
