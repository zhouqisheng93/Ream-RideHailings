package main

import (
	"fmt"
	"google.golang.org/grpc"
	"log"
	"net"
	"strconv"
	"taxi25k/comment_srv/service"
	pbc "taxi25k/common/proto/comment"
)

func main() {
	ip := "127.0.0.1"
	port := 50057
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
	pbc.RegisterCommentServer(s, &service.Service{})
	if err = s.Serve(listener); err != nil {
		log.Fatalf("服务启动失败")
	}
}
