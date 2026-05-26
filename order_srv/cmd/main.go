package main

import (
	"fmt"
	"google.golang.org/grpc"
	"log"
	"net"
	"strconv"
	_ "taxi25k/common/init"

	"taxi25k/common/pkg" // 你的高德客户端包路径
	pbo "taxi25k/common/proto/order"
	"taxi25k/order_srv/service"
)

func main() {
	ip := "127.0.0.1"
	port := 50053

	addr := ip + ":" + strconv.Itoa(port)

	// 1. 监听
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Printf("监听异常:%s\n", err)
		return
	}
	fmt.Printf("监听端口: %s\n", addr)

	// 2. 初始化高德地图客户端（关键！）
	// 👉 这里替换成你自己的高德地图 Web 服务 API Key
	amapKey := "4544925b52f79f1a5171767870d4bdfd"
	amapClient := pkg.NewAmapClient(amapKey)

	// 3. 实例化 gRPC
	s := grpc.NewServer()

	// 4. 在 gRPC 上注册微服务
	// 👉 这里把 amapClient 传给 Service，解决 nil 问题
	pbo.RegisterOrderServer(s, &service.Service{
		Amap: amapClient, // 注意：你的 Service 结构体里必须有 Amap 字段
	})

	// 5. 启动服务
	if err = s.Serve(listener); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
