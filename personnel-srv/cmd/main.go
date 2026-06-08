package main

import (
	"fmt"
	"google.golang.org/grpc"
	"log"
	"net"
	"strconv"
	_ "taxi25k/common/init"
	pbp "taxi25k/common/proto/personnel" //注意这个路径
	"taxi25k/personnel-srv/service"
)

func main() {

	//nacos_utils.NacosInit()
	ip := "127.0.0.1"
	port := 50058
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
	pbp.RegisterPersonnelServer(s, service.NewPersonnelService())

	//nacos_utils.RegisterServiceNacos(nacos_utils.NACOS_GRPC_SERVCIE_NAME, ip, port)

	// 4.启动服务端
	if err = s.Serve(listener); err != nil {
		log.Fatalf("服务启动失败")
	}
}
