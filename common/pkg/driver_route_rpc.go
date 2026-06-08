// ============================================================
// 【文件说明】司机路线变更通知 gRPC 服务端/客户端通用代码（JSON Codec 模式）
// 接口名称：update_driver_route_notification
// 目的：实时向司机提供最新的路线变更建议，防止误入积水区
// 业务流程：
//   1. 接收驾驶员ID + 当前坐标 + 障碍物类型
//   2. 匹配已知积水/事故区域
//   3. 生成避让路线建议 + 变道提醒
//   4. 返回路线轨迹点和预计节省时间
// ============================================================

package pkg

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
)

// ==================== 司机路线变更通知 消息类型定义 ====================

// DriverRouteNotificationReq 司机路线变更通知请求
// 参数说明：
//   - driver_id:   驾驶员ID（必填），用于关联司机信息和车辆位置
//   - current_lng: 当前经度（必填，GCJ-02坐标系）
//   - current_lat: 当前纬度（必填，GCJ-02坐标系）
//   - obstacle_type: 前方障碍物类型（必填）
//       可选值："accident"（事故）、"flooding"（积水）、"roadwork"（施工）、"closure"（封路）
//   - city:        所在城市（必填，如"深圳市"）
type DriverRouteNotificationReq struct {
	DriverId     int64   `json:"driver_id"`     // 驾驶员ID
	CurrentLng   float64 `json:"current_lng"`   // 当前经度
	CurrentLat   float64 `json:"current_lat"`   // 当前纬度
	ObstacleType string  `json:"obstacle_type"` // 障碍物类型（accident/flooding/roadwork/closure）
	City         string  `json:"city"`          // 所在城市
}

// Waypoint 导航轨迹点
// 用于描述建议路线的关键坐标点序列
type Waypoint struct {
	Lng         float64 `json:"lng"`          // 经度
	Lat         float64 `json:"lat"`          // 纬度
	Action      string  `json:"action"`       // 到达该点后的操作（如"左转"、"直行"、"右转进入辅路"）
	DistanceM   int32   `json:"distance_m"`   // 从当前位置到该点的距离（米）
	RoadName    string  `json:"road_name"`    // 道路名称
}

// HazardPoint 前方危险点信息
type HazardPoint struct {
	Lng          float64 `json:"lng"`           // 经度
	Lat          float64 `json:"lat"`           // 纬度
	Type         string  `json:"type"`          // 类型（accident/flooding/roadwork/closure）
	Description  string  `json:"description"`   // 危险描述
	Severity     string  `json:"severity"`      // 严重程度（low/medium/high/critical）
	DistanceM    int32   `json:"distance_m"`    // 距离（米）
}

// DriverRouteNotificationResp 司机路线变更通知响应
// 核心返回字段说明：
//   - suggested_waypoints:  建议避让路线的轨迹点序列，司机按顺序导航
//   - estimated_time_saved_min: 采用建议路线相比原路线预计节省的时间（分钟）
//   - lane_change_instruction:  当前时刻的变道指令（如"请尽快向右变道，走辅路避开前方积水区"）
//   - hazard_points:           前方检测到的所有危险点列表
//   - alternative_routes:      可选的备选路线名称列表
type DriverRouteNotificationResp struct {
	Code                    int32          `json:"code"`                       // 状态码 200-成功 400-参数错误 500-服务异常
	Msg                     string         `json:"msg"`                        // 状态消息
	SuggestedWaypoints      []Waypoint     `json:"suggested_waypoints"`        // 建议路线轨迹点
	EstimatedTimeSavedMin   int32          `json:"estimated_time_saved_min"`   // 预计节省时间（分钟）
	LaneChangeInstruction   string         `json:"lane_change_instruction"`    // 变道提醒指令
	HazardPoints            []HazardPoint  `json:"hazard_points"`             // 前方危险点列表
	AlternativeRoutes       []string       `json:"alternative_routes"`         // 备选路线名称
	ObstacleType            string         `json:"obstacle_type"`             // 返回确认的障碍物类型
}

// ==================== 服务端接口 ====================

// DriverRouteNotificationServer 司机路线变更通知服务接口
// 由 driver_srv/service 实现
type DriverRouteNotificationServer interface {
	// UpdateDriverRouteNotification 处理司机路线变更通知请求
	// 参数校验 → 危险区域匹配 → 路线生成 → 变道指令
	UpdateDriverRouteNotification(context.Context, *DriverRouteNotificationReq) (*DriverRouteNotificationResp, error)
}

// UnimplementedDriverRouteNotificationServer 未实现的默认桩
// 嵌入到 Service 结构体中提供向前兼容性
type UnimplementedDriverRouteNotificationServer struct{}

func (UnimplementedDriverRouteNotificationServer) UpdateDriverRouteNotification(context.Context, *DriverRouteNotificationReq) (*DriverRouteNotificationResp, error) {
	return nil, fmt.Errorf("method UpdateDriverRouteNotification not implemented")
}

// ==================== gRPC 服务注册 ====================

// DriverRouteNotificationServiceDesc gRPC 服务描述（JSON Codec）
var DriverRouteNotificationServiceDesc = grpc.ServiceDesc{
	ServiceName: "driver.DriverRouteNotification", // 服务全限定名
	HandlerType: (*DriverRouteNotificationServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "UpdateDriverRouteNotification",
			Handler:    _Driver_UpdateRouteNotification_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "driver_route.proto",
}

// RegisterDriverRouteNotificationServer 注册司机路线通知服务到 gRPC 服务器
func RegisterDriverRouteNotificationServer(s grpc.ServiceRegistrar, srv DriverRouteNotificationServer) {
	RegisterJSONCodec()
	s.RegisterService(&DriverRouteNotificationServiceDesc, srv)
}

// _Driver_UpdateRouteNotification_Handler gRPC 一元 RPC 处理器
func _Driver_UpdateRouteNotification_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DriverRouteNotificationReq)
	if err := dec(in); err != nil {
		return nil, err
	}

	if interceptor == nil {
		return srv.(DriverRouteNotificationServer).UpdateDriverRouteNotification(ctx, in)
	}

	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/driver.DriverRouteNotification/UpdateDriverRouteNotification",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(DriverRouteNotificationServer).UpdateDriverRouteNotification(ctx, req.(*DriverRouteNotificationReq))
	}
	return interceptor(ctx, in, info, handler)
}

// ==================== 客户端 ====================

// DriverRouteNotificationClient 司机路线通知服务客户端接口
type DriverRouteNotificationClient interface {
	UpdateDriverRouteNotification(ctx context.Context, in *DriverRouteNotificationReq, opts ...grpc.CallOption) (*DriverRouteNotificationResp, error)
}

// driverRouteNotificationClient 私有客户端实现
type driverRouteNotificationClient struct {
	cc grpc.ClientConnInterface
}

// NewDriverRouteNotificationClient 创建路线通知服务 gRPC 客户端
func NewDriverRouteNotificationClient(cc grpc.ClientConnInterface) DriverRouteNotificationClient {
	return &driverRouteNotificationClient{cc}
}

func (c *driverRouteNotificationClient) UpdateDriverRouteNotification(ctx context.Context, in *DriverRouteNotificationReq, opts ...grpc.CallOption) (*DriverRouteNotificationResp, error) {
	RegisterJSONCodec()
	cOpts := append([]grpc.CallOption{grpc.StaticMethod(), JSONForceCodec()}, opts...)

	out := new(DriverRouteNotificationResp)
	err := c.cc.Invoke(ctx, "/driver.DriverRouteNotification/UpdateDriverRouteNotification", in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}
