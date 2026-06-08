// Package service — 地图微服务业务逻辑层。
//
// 本文件实现打车场景下的路线规划核心业务，是 map-srv 中最关键的业务模块。
//
// 业务职责:
//   1. PlanRoute — 打车路线规划（含多策略/多路线/途经点/费用预估）
//   2. MeasureDistance — 司机-乘客距离匹配（派单辅助）
//   3. AroundSearch — 周边POI搜索（上车点确认辅助）
//
// 与高德API的映射关系:
//   PlanRoute       → /v3/direction/driving  驾车路径规划
//   MeasureDistance → /v3/distance           距离测量
//   AroundSearch    → /v3/place/around       周边搜索
//
// 打车场景路线规划流程:
//     用户选车 → 输入起终点 → 确定出行方式(快车/专车/顺风车)
//         ↓
//     RouteBusiness.PlanRoute()
//         ↓
//     出行方式 → 自动映射导航策略(ride_type → strategy)
//         ↓
//     调用高德驾车路线规划API
//         ↓
//     返回多路线方案 + 打车预估费 + 过路费 + 坐标点串
package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"taxi25k/common/pkg"
	pbs "taxi25k/common/proto/map"
)

// ========== 常量与映射表 ==========

// RideTypeStrategyMap 出行方式到导航策略的映射表。
//
// 不同出行方式关注的核心指标不同，路由策略也随之变化：
//   - 快车/专车/出租车: 用户核心诉求是"快"，所以速度优先
//   - 顺风车: 车主倾向于走距离较近的路线以降低油耗，所以距离优先
//
// 高德策略值说明:
//   0-速度优先  1-费用优先  2-距离优先  3-避开拥堵  4-多策略
var RideTypeStrategyMap = map[int32]int32{
	0: 0, // 默认 → 速度优先
	1: 0, // 快车 → 速度优先（乘客等不及）
	2: 0, // 专车 → 速度优先（高端服务更要快）
	3: 2, // 顺风车 → 距离优先（车主省油省钱）
	4: 0, // 出租车 → 速度优先（乘客导向）
}

// ========== 业务结构体 ==========

// RouteBusiness 路线规划业务层，封装所有与高德地图相关的路线计算逻辑。
//
// 结构体只依赖 AmapClient，不耦合任何 gRPC 或 HTTP 协议细节，
// 方便单元测试时可注入 mock 客户端。
//
// 使用示例:
//
//	biz := NewRouteBusiness(amapClient)
//	resp, err := biz.PlanRoute(ctx, &pbs.RoutePlanReq{
//	    Origin: "116.397428,39.90923",
//	    Destination: "116.415849,39.92141",
//	    RideType: 1, // 快车
//	})
type RouteBusiness struct {
	// amap 高德地图 HTTP 客户端，负责与高德 REST API 通信
	amap *pkg.AmapClient
}

// NewRouteBusiness 创建路线规划业务实例。
// 参数 amap 必须是一个已初始化的高德客户端（含有效 API Key）。
func NewRouteBusiness(amap *pkg.AmapClient) *RouteBusiness {
	return &RouteBusiness{amap: amap}
}

// ========== 核心业务：路线规划 ==========

// PlanRoute 打车路线规划核心业务方法。
//
// 这是 map-srv 最核心的业务入口，供 gRPC 的 RoutePlan 方法调用。
// 完整业务流程分为 4 个阶段：
//
//   Phase 1 — 参数校验:
//     校验起终点非空、经纬度格式合法（lng∈[-180,180], lat∈[-90,90]）
//     顺风车途经点逐一校验
//
//   Phase 2 — 策略映射:
//     根据 ride_type 从 RideTypeStrategyMap 中查找对应 strategy
//     若调用方已显式传入 strategy，优先使用调用方指定的值
//
//   Phase 3 — 高德API调用:
//     调用 AmapClient.RoutePlanV2()
//     支持多策略、途经点、扩展信息请求
//
//   Phase 4 — 响应组装:
//     将高德原始响应转换为 proto 结构体
//     推荐路线取 paths[0]（优先方案）
//     extensions="all" 时填充导航步骤(step)详情
//
// 返回信息:
//   - 多路线方案: 让前端可以展示多条路线供用户选择
//   - 打车预估费用: 高德根据市场行情预估
//   - 过路费: 用于价格明细展示
//   - 坐标点串: 用于前端地图绘制行驶轨迹
func (b *RouteBusiness) PlanRoute(ctx context.Context, req *pbs.RoutePlanReq) (*pbs.RoutePlanResp, error) {
	// ==================== Phase 1: 参数校验 ====================

	origin := strings.TrimSpace(req.Origin)
	dest := strings.TrimSpace(req.Destination)
	if origin == "" || dest == "" {
		return nil, fmt.Errorf("起点和终点不能为空")
	}

	// 校验起点经纬度格式
	if err := validateLngLat(origin); err != nil {
		return nil, fmt.Errorf("起点经纬度不合法: %w", err)
	}
	// 校验终点经纬度格式
	if err := validateLngLat(dest); err != nil {
		return nil, fmt.Errorf("终点经纬度不合法: %w", err)
	}

	// ==================== Phase 2: 策略映射 ====================

	// 如果调用方没有指定 strategy，根据 ride_type 自动选择默认策略
	strategy := req.Strategy
	if req.RideType > 0 {
		if s, ok := RideTypeStrategyMap[req.RideType]; ok {
			strategy = s
		}
	}

	// 顺风车且带有途经点（拼车场景），进行额外校验
	waypoints := strings.TrimSpace(req.Waypoints)
	if req.RideType == 3 && waypoints != "" {
		wps := strings.Split(waypoints, ";")
		for _, wp := range wps {
			if err := validateLngLat(wp); err != nil {
				return nil, fmt.Errorf("途经点不合法: %w", err)
			}
		}
	}

	// ==================== Phase 3: 调用高德API ====================

	// 默认只返回基本信息(base)，如果请求详细信息则传 "all"
	ext := req.Extensions
	if ext == "" {
		ext = "base"
	}

	detail, err := b.amap.RoutePlanV2(ctx, origin, dest, waypoints, int(strategy), ext)
	if err != nil {
		return nil, fmt.Errorf("路线规划失败: %w", err)
	}

	// ==================== Phase 4: 响应组装 ====================

	resp := &pbs.RoutePlanResp{
		TaxiCost: detail.TaxiCost,
	}

	// 遍历高德返回的所有路线方案，转换为 proto 结构
	resp.Paths = make([]*pbs.RoutePath, 0, len(detail.Paths))
	for _, p := range detail.Paths {
		path := &pbs.RoutePath{
			Distance:      int32(p.Distance),
			Duration:      int32(p.Duration),
			Strategy:      p.Strategy,
			Tolls:         p.Tolls,
			TollDistance:  int32(p.TollDistance),
			TrafficLights: int32(p.TrafficLights),
			Restriction:   int32(p.Restriction),
			Polyline:      p.Polyline,
		}

		// 仅当客户端请求详细信息(extensions="all") 时才填充导航步骤
		// 导航步骤数据量较大，默认不返回以节省带宽
		if ext == "all" {
			path.Steps = make([]*pbs.RouteStep, 0, len(p.Steps))
			for _, s := range p.Steps {
				step := &pbs.RouteStep{
					Instruction:     s.Instruction,
					RoadName:        s.RoadName,
					RoadNumber:      s.RoadNumber,
					Distance:        int32(s.Distance),
					Duration:        int32(s.Duration),
					Polyline:        s.Polyline,
					Action:          s.Action,
					AssistantAction: s.AssistantAction,
					Orientation:     s.Orientation,
					Tolls:           s.Tolls,
					TollRoad:        s.TollRoad,
				}
				path.Steps = append(path.Steps, step)
			}
		}

		resp.Paths = append(resp.Paths, path)
	}

	// 推荐路线取第一条方案作为快捷字段
	// 前端如果只展示单条路线，直接读取顶层 distance/duration/polyline 即可
	if len(resp.Paths) > 0 {
		first := resp.Paths[0]
		resp.Distance = first.Distance
		resp.Duration = first.Duration
		resp.Polyline = first.Polyline
		resp.Tolls = first.Tolls
	}

	return resp, nil
}

// ========== 辅助业务：距离测量 ==========

// MeasureDistance 司机-乘客距离测量业务。
//
// 使用场景:
//   乘客下单后，需要从附近N个候单司机中找出最近的人。
//   将每个司机的位置(lng,lat)作为 origins，乘客上车点作为 dest，
//   高德API返回每个司机到上车点的驾车距离和耗时。
//
// 输入说明:
//   - origins: 多个司机经纬度，用"|"分隔，最多支持100个
//   - dest: 乘客上车点 "lng,lat"
//   - type: 0-直线距离（快，精度低）/ 1-驾车距离（慢，精度高，推荐）
//
// 输出说明:
//   - results[] 中的顺序与输入 origins 的顺序一致
//   - 调用方拿到结果后按 distance 升序排列，推荐最近的司机
//
// 性能考虑:
//   - 驾车距离(type=1)单次请求约200-500ms
//   - 建议缓存热点区域的直线距离，减少驾车距离的调用次数
func (b *RouteBusiness) MeasureDistance(ctx context.Context, req *pbs.DistanceMeasureReq) (*pbs.DistanceMeasureResp, error) {
	if req.Origins == "" || req.Dest == "" {
		return nil, fmt.Errorf("起终点不能为空")
	}

	results, err := b.amap.DistanceMeasure(ctx, req.Origins, req.Dest, int(req.Type))
	if err != nil {
		return nil, fmt.Errorf("距离测量失败: %w", err)
	}

	resp := &pbs.DistanceMeasureResp{
		Results: make([]*pbs.DistResult, 0, len(results)),
	}
	origins := strings.Split(req.Origins, "|")

	// 将高德API的字符串结果转为 int32，与原输入 origins 一一对应
	for i, r := range results {
		dist, _ := strconv.Atoi(r.Distance)
		dur, _ := strconv.Atoi(r.Duration)

		origin := ""
		if i < len(origins) {
			origin = origins[i]
		}

		resp.Results = append(resp.Results, &pbs.DistResult{
			Distance: int32(dist),
			Duration: int32(dur),
			Origin:   origin,
		})
	}

	return resp, nil
}

// ========== 辅助业务：周边POI搜索 ==========

// AroundSearch 周边POI搜索业务。
//
// 使用场景:
//   乘客在 App 上选择上车点时，搜索附近的小区、地铁站、商场等地标，
//   帮助乘客精准定位上车位置。
//
// 注意事项:
//   - radius 默认 1000 米，过大可能导致结果过多且精度下降
//   - keywords 支持模糊匹配，建议用短关键词提高命中率
//   - 高德API对单IP调用频率有限制(约30次/秒)，注意限流
func (b *RouteBusiness) AroundSearch(ctx context.Context, req *pbs.AroundSearchReq) (*pbs.AroundSearchResp, error) {
	if req.Location == "" {
		return nil, fmt.Errorf("搜索中心点不能为空")
	}

	// 参数默认值: 搜索半径默认1km
	radius := int(req.Radius)
	if radius <= 0 {
		radius = 1000
	}

	// 参数默认值: 页码从第1页开始
	page := int(req.Page)
	if page <= 0 {
		page = 1
	}

	// 参数默认值: 每页最多20条
	pageSize := int(req.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}

	result, err := b.amap.AroundSearch(ctx, req.Location, radius, req.Keywords, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("周边搜索失败: %w", err)
	}

	// 将高德原始POI数据转换为 proto 结构
	count, _ := strconv.Atoi(result.Count)
	resp := &pbs.AroundSearchResp{
		Total:   int32(count),
		Pois:    make([]*pbs.PoiInfo, 0, len(result.POIs)),
	}

	for _, poi := range result.POIs {
		resp.Pois = append(resp.Pois, &pbs.PoiInfo{
			Name:     poi.Name,
			Address:  poi.Address,
			Location: poi.Location,
			Distance: poi.Distance,
			TypeDesc: poi.TypeDesc,
		})
	}

	return resp, nil
}

// ========== 工具函数 ==========

// validateLngLat 校验经纬度字符串是否合法。
//
// 合法格式: "经度,纬度"
//   - 经度范围: [-180, 180]
//   - 纬度范围: [-90, 90]
//
// 示例:
//
//	validateLngLat("116.397428,39.90923")  → nil
//	validateLngLat("200,50")              → error (经度超范围)
//	validateLngLat("abc,def")             → error (非数字)
func validateLngLat(s string) error {
	idx := strings.IndexByte(s, ',')
	if idx < 0 {
		return fmt.Errorf("格式错误，需要 lng,lat 格式")
	}

	lng, err := strconv.ParseFloat(strings.TrimSpace(s[:idx]), 64)
	if err != nil {
		return fmt.Errorf("经度解析失败: %w", err)
	}

	lat, err := strconv.ParseFloat(strings.TrimSpace(s[idx+1:]), 64)
	if err != nil {
		return fmt.Errorf("纬度解析失败: %w", err)
	}

	if lng < -180 || lng > 180 {
		return fmt.Errorf("经度超出范围(-180~180): %f", lng)
	}
	if lat < -90 || lat > 90 {
		return fmt.Errorf("纬度超出范围(-90~90): %f", lat)
	}

	return nil
}
