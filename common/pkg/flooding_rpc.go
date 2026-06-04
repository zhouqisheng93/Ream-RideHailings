// Package pkg 道路积水上报 gRPC 服务端/客户端通用代码（JSON Codec 模式）
// 遵循项目 Document 服务相同的自定义 gRPC 架构
// 不使用 protobuf 编解码，而是使用 JSON 进行序列化，便于前后端联调
package pkg

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
)

// ==================== 积水消息类型定义 ====================

// FloodReportRequest 积水上报请求
type FloodReportRequest struct {
	UserId      int64   `json:"user_id"`      // 用户ID（必填）
	FileURL     string  `json:"file_url"`     // 积水照片的七牛云存储URL（必填）
	FileName    string  `json:"file_name"`    // 原始文件名（仅用于记录）
	FileSize    int64   `json:"file_size"`    // 文件大小（字节）
	Longitude   float64 `json:"longitude"`    // 积水点经度（必填，GCJ-02坐标系）
	Latitude    float64 `json:"latitude"`     // 积水点纬度（必填）
	Description string  `json:"description"`  // 用户备注描述（可选，如"水深约20cm"）
	City        string  `json:"city"`         // 所属城市（必填）
}

// FloodReportResponse 积水上报响应
type FloodReportResponse struct {
	Code            int32    `json:"code"`             // 状态码 200-成功 500-失败
	Msg             string   `json:"msg"`              // 提示信息
	ReportId        int64    `json:"report_id"`        // 上报记录ID
	RiskLevel       string   `json:"risk_level"`       // 风险评估等级中文（低风险/中风险/高风险/严重积水）
	RiskDescription string   `json:"risk_description"` // 风险评估详细说明
	SafetyTips      []string `json:"safety_tips"`      // 安全出行提示
	AlertTriggered  bool     `json:"alert_triggered"`  // 是否触发了区域预警
	AlertMessage    string   `json:"alert_message"`    // 预警消息（若触发）
}

// ==================== 服务端接口 ====================

// FloodServer 积水服务接口（由 flooding_srv/service 实现）
type FloodServer interface {
	// ReportFlooding 处理道路积水上报请求
	// 包含：参数校验 → 风险评估 → 持久化 → 预警检测
	ReportFlooding(context.Context, *FloodReportRequest) (*FloodReportResponse, error)
}

// UnimplementedFloodServer 未实现的默认桩（供嵌入用）
type UnimplementedFloodServer struct{}

func (UnimplementedFloodServer) ReportFlooding(context.Context, *FloodReportRequest) (*FloodReportResponse, error) {
	return nil, fmt.Errorf("method ReportFlooding not implemented")
}

// ==================== gRPC 服务注册 ====================

// FloodServiceDesc gRPC 服务描述（JSON Codec）
var FloodServiceDesc = grpc.ServiceDesc{
	ServiceName: "flood.Flood",       // 服务全限定名
	HandlerType: (*FloodServer)(nil), // 接口类型
	Methods: []grpc.MethodDesc{
		{
			MethodName: "ReportFlooding",                        // RPC 方法名
			Handler:    _Flood_ReportFlooding_Handler,           // 处理器函数
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "flood.proto", // 协议文件名（仅标识）
}

// RegisterFloodServer 注册积水服务到 gRPC 服务器
// 用法：在 flooding_srv/cmd/main.go 中调用
//   pkg.RegisterFloodServer(s, svc)
func RegisterFloodServer(s grpc.ServiceRegistrar, srv FloodServer) {
	RegisterJSONCodec() // 确保 JSON 编解码器已注册
	s.RegisterService(&FloodServiceDesc, srv)
}

// _Flood_ReportFlooding_Handler gRPC 一元 RPC 处理器
func _Flood_ReportFlooding_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	// 1. 反序列化请求（JSON → FloodReportRequest）
	in := new(FloodReportRequest)
	if err := dec(in); err != nil {
		return nil, err
	}

	// 2. 如果没有拦截器，直接调用服务方法
	if interceptor == nil {
		return srv.(FloodServer).ReportFlooding(ctx, in)
	}

	// 3. 有拦截器时，通过拦截器链调用
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/flood.Flood/ReportFlooding",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(FloodServer).ReportFlooding(ctx, req.(*FloodReportRequest))
	}
	return interceptor(ctx, in, info, handler)
}

// ==================== 客户端 ====================

// FloodClient 积水服务客户端接口
type FloodClient interface {
	// ReportFlooding 调用积水上报 RPC
	ReportFlooding(ctx context.Context, in *FloodReportRequest, opts ...grpc.CallOption) (*FloodReportResponse, error)
}

// floodClient 私有实现
type floodClient struct {
	cc grpc.ClientConnInterface
}

// NewFloodClient 创建积水服务 gRPC 客户端
// 参数 cc：已建立的 gRPC 连接
func NewFloodClient(cc grpc.ClientConnInterface) FloodClient {
	return &floodClient{cc}
}

// ReportFlooding 客户端 RPC 调用
func (c *floodClient) ReportFlooding(ctx context.Context, in *FloodReportRequest, opts ...grpc.CallOption) (*FloodReportResponse, error) {
	RegisterJSONCodec() // 确保 JSON 编解码器已注册

	// 构造调用选项：JSON 编解码
	cOpts := append([]grpc.CallOption{grpc.StaticMethod(), JSONForceCodec()}, opts...)

	out := new(FloodReportResponse)
	err := c.cc.Invoke(ctx, "/flood.Flood/ReportFlooding", in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}
