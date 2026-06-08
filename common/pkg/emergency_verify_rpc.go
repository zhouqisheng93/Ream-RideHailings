// ============================================================
// 【文件说明】紧急标准验证 gRPC 服务端/客户端通用代码（JSON Codec 模式）
// 接口名称：verify_emergency_standards
// 目的：在极端天气下强制核验车辆及权限
// 业务流程：
//   1. 接收车辆类型 + 驾龄 + 应急物资状态 + 天气预警等级
//   2. 逐项验证：四驱检测 → 驾龄检测 → 物资检测
//   3. 所有项目通过才允许接单
//   4. 返回接单权限 + 详细原因
// ============================================================

package pkg

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
)

// ==================== 紧急标准验证 消息类型定义 ====================

// EmergencyVerifyReq 紧急标准验证请求
// 参数说明：
//   - driver_id:              驾驶员ID（必填）
//   - vehicle_drive_type:     车辆驱动类型（必填）
//       可选值："4WD"（四驱）、"FWD"（前驱）、"RWD"（后驱）
//   - emergency_supplies_ready: 应急物资是否已储备（必填）
//       包含：雨伞、反光背心、急救包、三角警示牌等
//   - weather_alert_level:    天气预警等级（必填）
//       可选值："red"（红色预警）、"orange"（橙色预警）、"yellow"（黄色预警）
//   - city:                   所在城市（必填）
type EmergencyVerifyReq struct {
	DriverId              int64  `json:"driver_id"`               // 驾驶员ID
	VehicleDriveType      string `json:"vehicle_drive_type"`      // 车辆驱动类型 4WD/FWD/RWD
	EmergencySuppliesReady bool  `json:"emergency_supplies_ready"` // 应急物资是否储备
	WeatherAlertLevel     string `json:"weather_alert_level"`     // 天气预警等级 red/orange/yellow
	City                  string `json:"city"`                    // 城市
}

// EmergencyVerifyResp 紧急标准验证响应
// 核心返回字段说明：
//   - can_accept_orders:   是否允许接单（true=通过验证, false=禁止接单）
//   - reason:              允许/禁止的具体原因说明
//   - requirements_passed: 本次验证通过的要求项列表
//   - requirements_failed: 本次验证未通过的要求项列表
//   - driving_years:        系统记录的司机驾龄
//   - vehicle_drive_type:   系统记录的车辆驱动类型
//   - weather_tips:        当前天气下的安全建议
type EmergencyVerifyResp struct {
	Code               int32    `json:"code"`                 // 状态码 200-成功 400-参数错误 500-异常
	Msg                string   `json:"msg"`                  // 状态消息
	CanAcceptOrders    bool     `json:"can_accept_orders"`    // 是否允许接单
	Reason             string   `json:"reason"`               // 详细原因
	RequirementsPassed []string `json:"requirements_passed"`  // 通过的要求项
	RequirementsFailed []string `json:"requirements_failed"`  // 未通过的要求项
	DrivingYears       int32    `json:"driving_years"`        // 系统记录的驾龄（年）
	VehicleDriveType   string   `json:"vehicle_drive_type"`   // 系统记录的驱动类型
	WeatherTips        string   `json:"weather_tips"`         // 天气安全建议
}

// ==================== 服务端接口 ====================

// EmergencyVerifyServer 紧急标准验证服务接口
type EmergencyVerifyServer interface {
	// VerifyEmergencyStandards 处理紧急标准验证请求
	// 逐项验证：四驱 → 驾龄 → 物资
	VerifyEmergencyStandards(context.Context, *EmergencyVerifyReq) (*EmergencyVerifyResp, error)
}

// UnimplementedEmergencyVerifyServer 未实现默认桩
type UnimplementedEmergencyVerifyServer struct{}

func (UnimplementedEmergencyVerifyServer) VerifyEmergencyStandards(context.Context, *EmergencyVerifyReq) (*EmergencyVerifyResp, error) {
	return nil, fmt.Errorf("method VerifyEmergencyStandards not implemented")
}

// ==================== gRPC 服务注册 ====================

var EmergencyVerifyServiceDesc = grpc.ServiceDesc{
	ServiceName: "driver.EmergencyVerify",
	HandlerType: (*EmergencyVerifyServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "VerifyEmergencyStandards",
			Handler:    _Driver_EmergencyVerify_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "emergency_verify.proto",
}

func RegisterEmergencyVerifyServer(s grpc.ServiceRegistrar, srv EmergencyVerifyServer) {
	RegisterJSONCodec()
	s.RegisterService(&EmergencyVerifyServiceDesc, srv)
}

func _Driver_EmergencyVerify_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(EmergencyVerifyReq)
	if err := dec(in); err != nil {
		return nil, err
	}

	if interceptor == nil {
		return srv.(EmergencyVerifyServer).VerifyEmergencyStandards(ctx, in)
	}

	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/driver.EmergencyVerify/VerifyEmergencyStandards",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(EmergencyVerifyServer).VerifyEmergencyStandards(ctx, req.(*EmergencyVerifyReq))
	}
	return interceptor(ctx, in, info, handler)
}

// ==================== 客户端 ====================

type EmergencyVerifyClient interface {
	VerifyEmergencyStandards(ctx context.Context, in *EmergencyVerifyReq, opts ...grpc.CallOption) (*EmergencyVerifyResp, error)
}

type emergencyVerifyClient struct {
	cc grpc.ClientConnInterface
}

func NewEmergencyVerifyClient(cc grpc.ClientConnInterface) EmergencyVerifyClient {
	return &emergencyVerifyClient{cc}
}

func (c *emergencyVerifyClient) VerifyEmergencyStandards(ctx context.Context, in *EmergencyVerifyReq, opts ...grpc.CallOption) (*EmergencyVerifyResp, error) {
	RegisterJSONCodec()
	cOpts := append([]grpc.CallOption{grpc.StaticMethod(), JSONForceCodec()}, opts...)

	out := new(EmergencyVerifyResp)
	err := c.cc.Invoke(ctx, "/driver.EmergencyVerify/VerifyEmergencyStandards", in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}
