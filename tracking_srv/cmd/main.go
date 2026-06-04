package main

import (
	"fmt"
	"google.golang.org/grpc"
	"log"
	"net"
	"strconv"

	"taxi25k/common/config"
	_ "taxi25k/common/init"
	pbt "taxi25k/common/proto/tracking"
	"taxi25k/tracking_srv/dao"
	"taxi25k/tracking_srv/service"
)

func main() {
	ip := "127.0.0.1"
	port := 50056

	addr := ip + ":" + strconv.Itoa(port)

	// 1. 监听TCP
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("监听异常: %s", err)
	}
	fmt.Printf("[追踪服务] 监听端口：%s\n", addr)

	// 2. 实例化DAO
	trackingDAO := dao.NewTrackingDAO(config.DB)

	// 3. 实例化Service（启动后台刷盘协程）
	svc := service.NewService(trackingDAO)

	// 4. 实例化gRPC
	s := grpc.NewServer()

	// 5. 注册追踪服务
	pbt.RegisterTrackingServer(s, svc)

	// 6. 启动服务
	fmt.Println("[追踪服务] 已就绪")
	if err = s.Serve(listener); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
