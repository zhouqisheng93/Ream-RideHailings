// Package pkg 避雨上车点导航 gRPC 服务端/客户端通用代码（JSON Codec 模式）
// 遵循项目 Traffic/Flood 服务相同的自定义 gRPC 架构
// 不使用 protobuf 编解码，使用 JSON 进行序列化
package pkg

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
)

// ==================== 避雨上车点消息类型定义 ====================

// CouponInfo 专属优惠券信息
type CouponInfo struct {
	CouponId       int32  `json:"coupon_id"`       // 优惠券ID
	Title          string `json:"title"`            // 券标题（如"雨天出行立减5元"）
	DiscountAmount int32  `json:"discount_amount"`  // 优惠金额（分）
	MinOrderAmount int32  `json:"min_order_amount"` // 最低消费（分）
	ExpireMinutes  int32  `json:"expire_minutes"`   // 有效期（分钟）
	CouponCode     string `json:"coupon_code"`      // 领取兑换码
}

// PickupPointItem 推荐上车点条目
type PickupPointItem struct {
	PointId            int32       `json:"point_id"`             // 上车点ID
	Name               string      `json:"name"`                 // 名称（如"科技园C口-雨棚上车点"）
	Longitude          float64     `json:"longitude"`            // 经度 GCJ-02
	Latitude           float64     `json:"latitude"`             // 纬度
	WalkingDistanceM   int32       `json:"walking_distance_m"`   // 步行距离（米）
	WalkingDurationMin int32       `json:"walking_duration_min"` // 步行耗时（分钟）
	AvailableCars      int32       `json:"available_cars"`       // 附近空车数量
	HasShelter         bool        `json:"has_shelter"`          // 是否有雨棚
	ShelterType        string      `json:"shelter_type"`         // 雨棚类型：covered(全遮盖)/half(半遮盖)
	ShelterDescription string      `json:"shelter_description"`  // 雨棚具体描述
	Coupon             *CouponInfo `json:"coupon"`               // 专属优惠券（可为nil）
	DistanceScore      float64     `json:"distance_score"`       // 距离评分 0-100，越大越近越推荐
}

// RainShelterPickupReq 避雨上车点推荐请求
type RainShelterPickupReq struct {
	UserId    int64   `json:"user_id"`   // 用户ID（必填）
	Longitude float64 `json:"longitude"` // 当前经度 GCJ-02（必填）
	Latitude  float64 `json:"latitude"`  // 当前纬度（必填）
	City      string  `json:"city"`      // 城市名称（必填，如"深圳市"）
}

// RainShelterPickupResp 避雨上车点推荐响应
type RainShelterPickupResp struct {
	Code         int32             `json:"code"`          // 状态码：200-成功
	Msg          string            `json:"msg"`           // 提示信息
	PickupPoints []PickupPointItem `json:"pickup_points"` // 推荐上车点列表（按推荐优先级排序）
	City         string            `json:"city"`          // 当前城市
	TotalCars    int32             `json:"total_cars"`    // 周边总空车数
	WeatherTip   string            `json:"weather_tip"`   // 天气提示语
	ServerTime   int64             `json:"server_time"`   // 服务端时间戳（毫秒）
}

// ==================== 服务端接口 ====================

// RainShelterServer 避雨上车点服务接口（由 rain_shelter_srv/service 实现）
type RainShelterServer interface {
	// GetPickupPoints 获取推荐避雨上车点列表
	GetPickupPoints(context.Context, *RainShelterPickupReq) (*RainShelterPickupResp, error)
}

// UnimplementedRainShelterServer 未实现的默认桩（提供向前兼容）
type UnimplementedRainShelterServer struct{}

func (UnimplementedRainShelterServer) GetPickupPoints(context.Context, *RainShelterPickupReq) (*RainShelterPickupResp, error) {
	return nil, fmt.Errorf("method GetPickupPoints not implemented")
}

// ==================== gRPC 服务注册 ====================

// RainShelterServiceDesc gRPC 服务描述（JSON Codec 模式）
var RainShelterServiceDesc = grpc.ServiceDesc{
	ServiceName: "rainshelter.RainShelter",           // 服务全限定名
	HandlerType: (*RainShelterServer)(nil),           // 接口类型
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetPickupPoints",                   // RPC 方法名
			Handler:    _RainShelter_GetPickupPoints_Handler, // 处理器函数
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "rainshelter.proto", // 协议文件名（仅标识）
}

// RegisterRainShelterServer 注册避雨上车点服务到 gRPC 服务器
// 用法：在 rain_shelter_srv/cmd/main.go 中调用
//
//	pkg.RegisterRainShelterServer(s, svc)
func RegisterRainShelterServer(s grpc.ServiceRegistrar, srv RainShelterServer) {
	RegisterJSONCodec() // 确保 JSON 编解码器已注册
	s.RegisterService(&RainShelterServiceDesc, srv)
}

// _RainShelter_GetPickupPoints_Handler gRPC 一元 RPC 处理器
func _RainShelter_GetPickupPoints_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	// 1. 反序列化请求（JSON → RainShelterPickupReq）
	in := new(RainShelterPickupReq)
	if err := dec(in); err != nil {
		return nil, err
	}

	// 2. 无拦截器 → 直接调用
	if interceptor == nil {
		return srv.(RainShelterServer).GetPickupPoints(ctx, in)
	}

	// 3. 有拦截器 → 通过拦截器链调用
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/rainshelter.RainShelter/GetPickupPoints",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(RainShelterServer).GetPickupPoints(ctx, req.(*RainShelterPickupReq))
	}
	return interceptor(ctx, in, info, handler)
}

// ==================== 客户端 ====================

// RainShelterClient 避雨上车点服务客户端接口
type RainShelterClient interface {
	// GetPickupPoints 调用避雨上车点推荐 RPC
	GetPickupPoints(ctx context.Context, in *RainShelterPickupReq, opts ...grpc.CallOption) (*RainShelterPickupResp, error)
}

// rainShelterClient 私有实现
type rainShelterClient struct {
	cc grpc.ClientConnInterface
}

// NewRainShelterClient 创建避雨上车点 gRPC 客户端
// 参数 cc：已建立连接的 gRPC 连接（如 config.RainShelterConn）
func NewRainShelterClient(cc grpc.ClientConnInterface) RainShelterClient {
	return &rainShelterClient{cc}
}

// GetPickupPoints 客户端 RPC 调用
func (c *rainShelterClient) GetPickupPoints(ctx context.Context, in *RainShelterPickupReq, opts ...grpc.CallOption) (*RainShelterPickupResp, error) {
	RegisterJSONCodec() // 确保 JSON 编解码器已注册

	// 构造调用选项：JSON 编解码
	cOpts := append([]grpc.CallOption{grpc.StaticMethod(), JSONForceCodec()}, opts...)

	out := new(RainShelterPickupResp)
	err := c.cc.Invoke(ctx, "/rainshelter.RainShelter/GetPickupPoints", in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}
