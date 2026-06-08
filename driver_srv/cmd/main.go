package main

import (
	"fmt"
	"log"
	"net"
	"strconv"
	_ "taxi25k/common/init"
	"taxi25k/common/monitoring"
	"taxi25k/common/pkg"
	pbd "taxi25k/common/proto/driver"
	"taxi25k/driver_srv/service"

	"google.golang.org/grpc"
)

func main() {
	// 初始化性能分析工具链（基础端口 6080）
	monitoring.InitServiceMonitor("driver-service", 6080)

	ip := "127.0.0.1"
	port := 50052
	// 地址
	addr := ip + ":" + strconv.Itoa(port)
	// 1.监听
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("监听异常:%s\n", err)
	}
	fmt.Printf("监听端口：%s\n", addr)
	// 2.实例化gRPC
	s := grpc.NewServer()
	// 3.在gRPC上注册微服务
	pbd.RegisterDriverServer(s, &service.Service{})
	// 4.注册证件文档服务
	pkg.RegisterDocumentServer(s, &service.DocumentService{})
	// 5.注册司机路线变更通知服务（update_driver_route_notification）
	pkg.RegisterDriverRouteNotificationServer(s, &service.DriverRouteService{})
	// 6.注册紧急标准验证服务（verify_emergency_standards）
	pkg.RegisterEmergencyVerifyServer(s, &service.EmergencyVerifyService{})
	if err = s.Serve(listener); err != nil {
		log.Fatalf("服务启动失败")
	}
}
