package main

import (
	"fmt"
	"log"
	"net"
	"strconv"
	"taxi25k/common/pkg"

	"google.golang.org/grpc"

	_ "taxi25k/common/init"
	pbs "taxi25k/common/proto/map"
	"taxi25k/map_srv/service"
)

func main() {
	// 1. 初始化高德地图客户端（替换为你的Key）
	amapKey := "4544925b52f79f1a5171767870d4bdfd"
	amapClient := pkg.NewAmapClient(amapKey)

	// 2. 初始化 MapService，注入高德客户端
	mapService := service.NewMapService(amapClient)

	// 3. 配置监听地址
	ip := "127.0.0.1"
	port := 50059
	addr := ip + ":" + strconv.Itoa(port)

	// 4. 启动监听
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("监听异常: %s\n", err)
	}
	fmt.Printf("监听端口: %s\n", addr)

	// 5. 实例化 gRPC 服务
	s := grpc.NewServer()

	// 6. 注册 Map 微服务（这里是修正点）
	pbs.RegisterMapServer(s, mapService)

	// 7. 注册到 Nacos（需要时解除注释）
	// nacos_utils.RegisterServiceNacos(nacos_utils.NACOS_GRPC_MAP_NAME, ip, port)

	// 8. 启动服务
	log.Printf("map-srv 启动成功，地址: %s\n", addr)
	if err = s.Serve(listener); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
