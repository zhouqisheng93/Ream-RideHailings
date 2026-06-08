package main

import (
	"log"
	"net"
	"strconv"
	_ "taxi25k/common/init"
	"taxi25k/common/monitoring"
	"taxi25k/common/pkg/consts"
	pbs "taxi25k/common/proto/map"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"taxi25k/common/pkg" // 你的高德客户端包路径
	pbo "taxi25k/common/proto/order"

	"taxi25k/order_srv/service"
)

func main() {
	// 初始化性能分析工具链
	// 基础端口 6070，pprof 在 6070, expvar 在 6071, trace 在 6072, block 在 6073, prometheus 在 6074
	monitoring.InitServiceMonitor("order-service", 6070)

	// 1. 初始化高德客户端

	amapClient := pkg.NewAmapClient(consts.AmapKey)

	// 2. 连接 map-srv gRPC 服务
	mapSrvAddr := "127.0.0.1:50059" // 你的 map-srv 端口
	mapConn, err := grpc.Dial(mapSrvAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("连接 map-srv 失败: %v", err)
	}
	defer mapConn.Close()
	mapClient := pbs.NewMapClient(mapConn)

	// 3. 初始化 OrderService，注入 amap 和 mapClient
	orderService := service.NewService(amapClient, mapClient)

	// 4. 启动 order-srv gRPC 服务
	port := 50053
	addr := "127.0.0.1:" + strconv.Itoa(port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("监听失败: %v", err)
	}

	s := grpc.NewServer()
	pbo.RegisterOrderServer(s, orderService)

	log.Printf("order-srv 启动成功，地址: %s", addr)
	if err := s.Serve(listener); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
