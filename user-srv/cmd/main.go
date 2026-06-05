package main

import (
	"fmt"
	"log"
	"net"
	"strconv"
	_ "taxi25k/common/init"
	"taxi25k/common/monitoring"
	pb "taxi25k/common/proto/user"
	"taxi25k/user-srv/service"

	"google.golang.org/grpc"
)

func main() {
	// 初始化性能分析工具链（基础端口 6090）
	monitoring.InitServiceMonitor("user-service", 6090)

	//nacos_utils.NacosInit()
	ip := "127.0.0.1"
	port := 50051
	// 地址
	addr := ip + ":" + strconv.Itoa(port)
	// 1.监听
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Printf("监听异常:%s\n", err)
	}
	fmt.Printf("监听端口：%s\n", addr)
	// 2.实例化gRPC
	s := grpc.NewServer()
	// 3.在gRPC上注册微服务
	pb.RegisterUserServer(s, &service.Service{})

	//nacos_utils.RegisterServiceNacos(nacos_utils.NACOS_GRPC_SERVCIE_NAME, ip, port)

	// 4.启动服务端
	if err = s.Serve(listener); err != nil {
		log.Fatalf("服务启动失败")
	}
}
