package main

import (
	"log"
	"taxi25k/api-gateway/router"
	_ "taxi25k/common/init"
	"taxi25k/common/srv_client"
	"taxi25k/common/ws"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化 WebSocket Hub
	ws.InitHub()

	srv_client.GrpcInit()
	r := gin.Default()

	// CORS 跨域配置 — 允许前端页面（file:// 或不同端口）访问
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "token", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 全局处理 OPTIONS 预检请求 — 必须在路由注册之前，避免被鉴权中间件拦截
	r.Use(func(c *gin.Context) {
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	router.Router(r)
	if err := r.Run(":8000"); err != nil {
		log.Fatalf("服务启动失败")
	}
}
