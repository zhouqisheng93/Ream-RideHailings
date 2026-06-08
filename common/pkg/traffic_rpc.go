// Package pkg 动态路线/交通提醒 gRPC 服务端/客户端通用代码（JSON Codec 模式）
// 遵循项目 Flood 服务相同的自定义 gRPC 架构
// 不使用 protobuf 编解码，使用 JSON 进行序列化
package pkg

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
)

// ==================== 交通提醒消息类型定义 ====================

// TrafficNotificationItem 单条交通预警通知
type TrafficNotificationItem struct {
	Id          int64   `json:"id"`           // 通知唯一ID
	Type        string  `json:"type"`         // 通知类型: accident/lane_change/congestion/roadwork/closure
	Title       string  `json:"title"`        // 通知标题
	Description string  `json:"description"`  // 通知详细描述
	Severity    string  `json:"severity"`     // 严重程度: low/medium/high/critical
	Longitude   float64 `json:"longitude"`    // 事件发生经度
	Latitude    float64 `json:"latitude"`     // 事件发生纬度
	Timestamp   int64   `json:"timestamp"`    // 事件时间戳（毫秒）
	DistanceM   int32   `json:"distance_m"`   // 距离当前位置（米）
}

// TrafficRouteOption 可选替代路线
type TrafficRouteOption struct {
	RouteId          int32    `json:"route_id"`          // 路线唯一ID
	RouteName        string   `json:"route_name"`        // 路线名称
	DurationMin      int32    `json:"duration_min"`      // 预计耗时（分钟）
	DistanceKm       float64  `json:"distance_km"`       // 总距离（公里）
	TollFee          int32    `json:"toll_fee"`          // 预计过路费（元）
	Description      string   `json:"description"`       // 路线简要描述
	IsCurrent        bool     `json:"is_current"`        // 是否为当前选中路线
	TrafficCondition string   `json:"traffic_condition"` // 交通状况: smooth/slow/congested/jammed
	Highlights       []string `json:"highlights"`        // 路线亮点标签
}

// PushTrafficNotificationReq 交通提醒请求
// 携带用户/司机当前行程上下文 + 操作指令
type PushTrafficNotificationReq struct {
	UserId    int64   `json:"user_id"`    // 用户ID（乘客ID，必填）
	OrderId   int64   `json:"order_id"`   // 当前订单ID（必填）
	DriverId  int64   `json:"driver_id"`  // 司机ID（必填）
	Longitude float64 `json:"longitude"`  // 当前实时经度（必填，GCJ-02）
	Latitude  float64 `json:"latitude"`   // 当前实时纬度（必填）
	City      string  `json:"city"`       // 当前城市名称（必填）
	Action    string  `json:"action"`     // 操作指令: refresh / switch_route / lock_selection
	RouteId   int32   `json:"route_id"`   // 路线ID（switch_route/lock_selection 时必填）
}

// PushTrafficNotificationResp 交通提醒响应
// 动态路线面板完整数据
type PushTrafficNotificationResp struct {
	Code           int32                     `json:"code"`             // 业务状态码 200=成功
	Msg            string                    `json:"msg"`              // 状态消息
	Notifications  []TrafficNotificationItem `json:"notifications"`    // 当前交通预警列表
	Routes         []TrafficRouteOption      `json:"routes"`           // 可选替代路线列表
	CurrentRouteId int32                     `json:"current_route_id"` // 当前选中/锁定的路线ID
	RouteLocked    bool                      `json:"route_locked"`     // 是否已锁定路线
	ServerTime     int64                     `json:"server_time"`      // 服务器当前时间戳（毫秒）
	ActionResult   string                    `json:"action_result"`    // 操作结果消息
}

// ==================== 服务端接口 ====================

// TrafficServer 交通提醒服务接口（由 traffic_srv/service 实现）
type TrafficServer interface {
	// PushTrafficNotification 处理交通提醒请求
	// refresh: 返回实时通知+路线列表
	// switch_route: 切换到指定路线
	// lock_selection: 锁定当前路线（不再推送切换建议）
	PushTrafficNotification(context.Context, *PushTrafficNotificationReq) (*PushTrafficNotificationResp, error)
}

// UnimplementedTrafficServer 未实现的默认桩
type UnimplementedTrafficServer struct{}

func (UnimplementedTrafficServer) PushTrafficNotification(context.Context, *PushTrafficNotificationReq) (*PushTrafficNotificationResp, error) {
	return nil, fmt.Errorf("method PushTrafficNotification not implemented")
}

// ==================== gRPC 服务注册 ====================

// TrafficServiceDesc gRPC 服务描述（JSON Codec 模式）
var TrafficServiceDesc = grpc.ServiceDesc{
	ServiceName: "traffic.Traffic",        // 服务全限定名
	HandlerType: (*TrafficServer)(nil),    // 接口类型
	Methods: []grpc.MethodDesc{
		{
			MethodName: "PushTrafficNotification",              // RPC 方法名
			Handler:    _Traffic_PushTrafficNotification_Handler, // 处理器函数
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "traffic.proto", // 协议文件名（仅标识）
}

// RegisterTrafficServer 注册交通提醒服务到 gRPC 服务器
func RegisterTrafficServer(s grpc.ServiceRegistrar, srv TrafficServer) {
	RegisterJSONCodec() // 确保 JSON 编解码器已注册
	s.RegisterService(&TrafficServiceDesc, srv)
}

// _Traffic_PushTrafficNotification_Handler gRPC 一元 RPC 处理器
func _Traffic_PushTrafficNotification_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	// 1. 反序列化请求（JSON → PushTrafficNotificationReq）
	in := new(PushTrafficNotificationReq)
	if err := dec(in); err != nil {
		return nil, err
	}

	// 2. 无拦截器 → 直接调用
	if interceptor == nil {
		return srv.(TrafficServer).PushTrafficNotification(ctx, in)
	}

	// 3. 有拦截器 → 通过拦截器链调用
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/traffic.Traffic/PushTrafficNotification",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(TrafficServer).PushTrafficNotification(ctx, req.(*PushTrafficNotificationReq))
	}
	return interceptor(ctx, in, info, handler)
}

// ==================== 客户端 ====================

// TrafficClient 交通提醒服务客户端接口
type TrafficClient interface {
	// PushTrafficNotification 调用交通提醒 RPC
	PushTrafficNotification(ctx context.Context, in *PushTrafficNotificationReq, opts ...grpc.CallOption) (*PushTrafficNotificationResp, error)
}

// trafficClient 私有实现
type trafficClient struct {
	cc grpc.ClientConnInterface
}

// NewTrafficClient 创建交通提醒服务 gRPC 客户端
func NewTrafficClient(cc grpc.ClientConnInterface) TrafficClient {
	return &trafficClient{cc}
}

// PushTrafficNotification 客户端 RPC 调用
func (c *trafficClient) PushTrafficNotification(ctx context.Context, in *PushTrafficNotificationReq, opts ...grpc.CallOption) (*PushTrafficNotificationResp, error) {
	RegisterJSONCodec() // 确保 JSON 编解码器已注册

	cOpts := append([]grpc.CallOption{grpc.StaticMethod(), JSONForceCodec()}, opts...)

	out := new(PushTrafficNotificationResp)
	err := c.cc.Invoke(ctx, "/traffic.Traffic/PushTrafficNotification", in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}
