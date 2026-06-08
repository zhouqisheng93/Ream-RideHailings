// Package main 避雨上车点导航微服务 启动入口（rain_shelter_srv）
// 监听端口：50061
// 职责：接收用户查询请求 → 模拟推荐上车点 → 计算步行距离 → 返回优惠券
// gRPC 模式：JSON Codec（与 Traffic/Flood 服务相同）
package main

import (
	"fmt"
	"log"
	"net"
	"strconv"

	"google.golang.org/grpc"

	"taxi25k/common/config"
	_ "taxi25k/common/init" // 自动初始化 MySQL、Redis、Nacos 等基础设施
	"taxi25k/common/pkg"    // 避雨上车点 JSON Codec 注册器
	"taxi25k/rain_shelter_srv/dao"
	"taxi25k/rain_shelter_srv/service"
)

func main() {
	// ==================== 1. 服务网络配置 ====================
	ip := "127.0.0.1"
	port := 50061 // 避雨上车点导航服务独占端口

	addr := ip + ":" + strconv.Itoa(port)

	// ==================== 2. 监听 TCP 端口 ====================
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("[避雨上车点服务] 端口监听异常: %s\n", err)
	}
	fmt.Printf("[避雨上车点服务] 监听端口: %s\n", addr)

	// ==================== 3. 实例化 DAO 层 ====================
	rainShelterDAO := dao.NewRainShelterDAO(config.DB)

	// ==================== 4. 实例化 Service 层 ====================
	// Service 实现了 pkg.RainShelterServer 接口，包含上车点推荐引擎
	svc := service.NewService(rainShelterDAO)

	// ==================== 5. 创建 gRPC 服务器实例 ====================
	s := grpc.NewServer()

	// ==================== 6. 注册避雨上车点服务到 gRPC（JSON Codec 模式） ====================
	pkg.RegisterRainShelterServer(s, svc)

	// ==================== 7. 启动 gRPC 服务 ====================
	fmt.Println("[避雨上车点服务] 已就绪，等待避雨上车点推荐请求...")
	if err = s.Serve(listener); err != nil {
		log.Fatalf("[避雨上车点服务] 启动失败: %v\n", err)
	}
}
