package main

import (
	"log"
	"taxi25k/api-gateway/router"
	_ "taxi25k/common/init"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	router.Router(r)
	if err := r.Run(":8000"); err != nil {
		log.Fatalf("服务启动失败")
	}
}
