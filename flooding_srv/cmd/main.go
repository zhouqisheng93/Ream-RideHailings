// Package main 道路积水上报微服务 启动入口（flooding_srv）
// 监听端口：50057
// 职责：接收前端积水反馈 → 风险评估引擎 → 数据持久化 → 区域预警推送
// gRPC 模式：JSON Codec（与 Document 服务相同）
package main

import (
	"fmt"
	"log"
	"net"
	"strconv"

	"google.golang.org/grpc"

	"taxi25k/common/config"
	_ "taxi25k/common/init" // 自动初始化 MySQL、Redis、Nacos 等基础设施
	"taxi25k/common/pkg"    // 积水服务 JSON Codec 注册器
	"taxi25k/flooding_srv/dao"
	"taxi25k/flooding_srv/service"
)

func main() {
	// ==================== 1. 服务网络配置 ====================
	ip := "127.0.0.1"
	port := 50057 // 积水服务独占端口

	addr := ip + ":" + strconv.Itoa(port)

	// ==================== 2. 监听 TCP 端口 ====================
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("[积水服务] 端口监听异常: %s\n", err)
	}
	fmt.Printf("[积水服务] 监听端口: %s\n", addr)

	// ==================== 3. 实例化 DAO 层 ====================
	// FloodDAO 封装所有积水上报相关的数据库操作
	floodDAO := dao.NewFloodDAO(config.DB)

	// ==================== 4. 实例化 Service 层 ====================
	// Service 实现了 pkg.FloodServer 接口，包含风险评估引擎
	svc := service.NewService(floodDAO)

	// ==================== 5. 创建 gRPC 服务器实例 ====================
	s := grpc.NewServer()

	// ==================== 6. 注册积水服务到 gRPC（JSON Codec 模式） ====================
	// 与 Document 服务使用相同的注册方式，无需生成 protobuf 桩代码
	pkg.RegisterFloodServer(s, svc)

	// ==================== 7. 启动 gRPC 服务 ====================
	fmt.Println("[积水服务] 已就绪，等待道路积水上报请求...")
	if err = s.Serve(listener); err != nil {
		log.Fatalf("[积水服务] 启动失败: %v\n", err)
	}
}
