// Package main map-srv 微服务入口。
//
// map-srv 是打车系统的地图服务，提供以下核心能力：
//   - 路线规划: 基于高德驾车路径规划API，返回距离/时长/路线方案/预估费用
//   - 距离测量: 批量计算司机到乘客上车点的驾车距离（派单辅助）
//   - 周边搜索: 搜索附近POI帮助乘客确认上车位置
//
// 服务发现:
//   当前通过固定地址 127.0.0.1:50059 暴露 gRPC 服务，
//   可选注册到 Nacos (端口 8848) 实现服务自动发现。
//   order-srv 通过直连方式调用本服务。
//
// 启动顺序:
//   1. 初始化高德地图客户端（注入API Key）
//   2. 创建 gRPC 服务实例
//   3. 注册 gRPC 服务到端口
//   4. (可选) 注册到 Nacos 服务中心
//   5. 启动监听，等待请求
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

// main map-srv 微服务启动入口。
//
// 初始化流程:
//
//	┌─ 高德客户端初始化 (AmapClient ← API Key)
//	├─ Service 层初始化 (NewMapService ← AmapClient)
//	├─ RouteBusiness 自动创建 (NewRouteBusiness ← AmapClient)
//	├─ gRPC Server 创建与注册
//	├─ 可选: Nacos 服务注册
//	└─ gRPC 端口监听 (:50059)
func main() {
	// 1. 初始化高德地图客户端
	//    使用高德 Web 服务 API Key 创建 HTTP 客户端
	//    超时设置: 10 秒（在 NewAmapClient 内部设定）
	amapKey := "4544925b52f79f1a5171767870d4bdfd"
	amapClient := pkg.NewAmapClient(amapKey)

	// 2. 初始化地图服务实例
	//    注入高德客户端，Service 内部自动创建 RouteBusiness 业务层
	mapService := service.NewMapService(amapClient)

	// 3. 配置 gRPC 监听地址
	//    order-srv 通过 127.0.0.1:50059 直连本服务
	ip := "127.0.0.1"
	port := 50059
	addr := ip + ":" + strconv.Itoa(port)

	// 4. 创建 TCP 监听器
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("监听异常: %s\n", err)
	}
	fmt.Printf("监听端口: %s\n", addr)

	// 5. 创建 gRPC 服务端
	s := grpc.NewServer()

	// 6. 注册 Map 服务到 gRPC
	//    proto 定义: service Map { rpc RoutePlan; rpc DistanceMeasure; rpc AroundSearch; }
	pbs.RegisterMapServer(s, mapService)

	// 7. (可选) 注册到 Nacos 服务发现
	//    解除注释后在 Nacos 控制台可看到 map-srv 实例
	//    nacos_utils.RegisterServiceNacos(nacos_utils.NACOS_GRPC_MAP_NAME, ip, port)

	// 8. 启动 gRPC 服务，永久阻塞等待请求
	log.Printf("map-srv 启动成功，地址: %s\n", addr)
	if err = s.Serve(listener); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
