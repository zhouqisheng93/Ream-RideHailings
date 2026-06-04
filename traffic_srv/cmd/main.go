// Package main 动态路线/交通提醒微服务 启动入口（traffic_srv）
// 监听端口：50060
// 职责：接收前端轮询/操作请求 → 模拟交通事件引擎 → 路线推荐 → 持久化
// gRPC 模式：JSON Codec（与 Flood 服务相同）
package main

import (
	"fmt"
	"log"
	"net"
	"strconv"

	"google.golang.org/grpc"

	"taxi25k/common/config"
	_ "taxi25k/common/init" // 自动初始化 MySQL、Redis、Nacos 等基础设施
	"taxi25k/common/pkg"    // 交通服务 JSON Codec 注册器
	"taxi25k/traffic_srv/dao"
	"taxi25k/traffic_srv/service"
)

func main() {
	// ==================== 1. 服务网络配置 ====================
	ip := "127.0.0.1"
	port := 50060 // 交通提醒服务独占端口

	addr := ip + ":" + strconv.Itoa(port)

	// ==================== 2. 监听 TCP 端口 ====================
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("[交通提醒服务] 端口监听异常: %s\n", err)
	}
	fmt.Printf("[交通提醒服务] 监听端口: %s\n", addr)

	// ==================== 3. 实例化 DAO 层 ====================
	trafficDAO := dao.NewTrafficDAO(config.DB)

	// ==================== 4. 实例化 Service 层 ====================
	// Service 实现了 pkg.TrafficServer 接口，包含交通事件模拟引擎
	svc := service.NewService(trafficDAO)

	// ==================== 5. 创建 gRPC 服务器实例 ====================
	s := grpc.NewServer()

	// ==================== 6. 注册交通提醒服务到 gRPC（JSON Codec 模式） ====================
	pkg.RegisterTrafficServer(s, svc)

	// ==================== 7. 启动 gRPC 服务 ====================
	fmt.Println("[交通提醒服务] 已就绪，等待动态路线/交通提醒请求...")
	if err = s.Serve(listener); err != nil {
		log.Fatalf("[交通提醒服务] 启动失败: %v\n", err)
	}
}
