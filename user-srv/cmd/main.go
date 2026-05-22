package main

import (
	"fmt"
	"google.golang.org/grpc"
	"net"
	_ "taxi25k/common/init"
	"taxi25k/user-srv/service"
	pb "wtaxi25k/common/proto/user"
)

func main() {

	addr := "127.0.0.1:50051"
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
	// 4.启动服务端
	s.Serve(listener)

}
