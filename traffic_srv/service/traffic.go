// Package service 动态路线/交通提醒微服务核心逻辑（JSON Codec gRPC 模式）
// 功能流程：接收轮询/操作请求 → 模拟交通事件引擎 → 路线推荐 → 返回动态面板数据
// 支持的交互操作：refresh(刷新)、switch_route(切换路线)、lock_selection(锁定选择)
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"time"

	"taxi25k/common/models"
	"taxi25k/common/pkg"
	"taxi25k/traffic_srv/dao"
)

// Service 交通提醒微服务（实现 pkg.TrafficServer gRPC 接口）
type Service struct {
	pkg.UnimplementedTrafficServer // 嵌入默认实现（向前兼容）
	dao                            *dao.TrafficDAO
}

// NewService 创建交通提醒服务实例
func NewService(d *dao.TrafficDAO) *Service {
	return &Service{dao: d}
}

// ==================== 核心 RPC 方法 ====================

// PushTrafficNotification 动态路线/交通提醒（主方法）
// 功能流程：
//   1. 参数校验
//   2. 根据 action 分发处理：
//      - refresh:       模拟生成附近交通通知 + 随机路线
//      - switch_route:  切换到指定路线（更新DB + 返回确认）
//      - lock_selection: 锁定当前选定路线
//   3. 持久化通知记录到 MySQL
//   4. 返回动态路线面板完整数据
func (s *Service) PushTrafficNotification(ctx context.Context, r *pkg.PushTrafficNotificationReq) (*pkg.PushTrafficNotificationResp, error) {
	// Step 1: 参数校验
	if r.UserId <= 0 || r.OrderId <= 0 || r.DriverId <= 0 {
		return &pkg.PushTrafficNotificationResp{Code: 400, Msg: "user_id / order_id / driver_id 不能为空或小于等于0"}, nil
	}
	if r.Longitude < -180 || r.Longitude > 180 || r.Latitude < -90 || r.Latitude > 90 {
		return &pkg.PushTrafficNotificationResp{Code: 400, Msg: "经纬度坐标不合法"}, nil
	}
	if r.City == "" {
		return &pkg.PushTrafficNotificationResp{Code: 400, Msg: "城市名称不能为空"}, nil
	}
	if r.Action == "" {
		return &pkg.PushTrafficNotificationResp{Code: 400, Msg: "操作指令 action 不能为空，可选值: refresh / switch_route / lock_selection"}, nil
	}

	nowMs := time.Now().UnixMilli()

	// Step 2: 根据 action 分发处理
	switch r.Action {
	case models.TrafficActionRefresh:
		return s.handleRefresh(ctx, r, nowMs)
	case models.TrafficActionSwitchRoute:
		return s.handleSwitchRoute(ctx, r, nowMs)
	case models.TrafficActionLockSelection:
		return s.handleLockSelection(ctx, r, nowMs)
	default:
		return &pkg.PushTrafficNotificationResp{
			Code: 400,
			Msg:  fmt.Sprintf("未知的操作指令: %s，可选值: refresh / switch_route / lock_selection", r.Action),
		}, nil
	}
}

// ==================== Action: refresh — 刷新动态路线面板 ====================

// handleRefresh 处理刷新请求
// 模拟生成附近交通事件 + 可选路线列表
func (s *Service) handleRefresh(_ context.Context, r *pkg.PushTrafficNotificationReq, nowMs int64) (*pkg.PushTrafficNotificationResp, error) {
	// 1. 模拟生成交通通知（基于坐标随机生成）
	notifications := simulateTrafficNotifications(r.Longitude, r.Latitude, r.City, nowMs)

	// 2. 模拟生成可选路线列表
	routes := simulateRouteOptions(r.OrderId, r.Longitude, r.Latitude, r.City)

	// 3. 检查是否有锁定路线（仅在 DB 可用时查询）
	routeLocked := false
	if s.dao != nil {
		isLocked, err := s.dao.IsRouteLocked(r.OrderId)
		if err == nil {
			routeLocked = isLocked
		}
	}

	// 4. 持久化通知记录（批量写入DB，仅在 DB 可用时）
	if s.dao != nil && len(notifications) > 0 {
		var dbNotifications []models.TrafficNotification
		for _, n := range notifications {
			dbNotifications = append(dbNotifications, models.TrafficNotification{
				UserId:      r.UserId,
				OrderId:     r.OrderId,
				DriverId:    r.DriverId,
				NotifType:   n.Type,
				Title:       n.Title,
				Description: n.Description,
				Severity:    n.Severity,
				Longitude:   n.Longitude,
				Latitude:    n.Latitude,
				DistanceM:   n.DistanceM,
				City:        r.City,
				PushStatus:  1, // 已推送
			})
		}
		if err := s.dao.BatchInsertNotifications(dbNotifications); err != nil {
			log.Printf("[交通提醒] 批量写入通知失败: %v", err)
		}
		// 回填数据库ID
		for i := range dbNotifications {
			notifications[i].Id = int64(dbNotifications[i].ID)
		}
	}

	// 5. 路线持久化（首次刷新时写入路线到DB，仅在 DB 可用时）
	if s.dao != nil {
		existingRoutes, _ := s.dao.GetRoutesByOrder(r.OrderId)
		if len(existingRoutes) == 0 {
			var dbRoutes []models.TrafficRoute
			for _, rt := range routes {
				hlJSON, _ := json.Marshal(rt.Highlights)
				dbRoutes = append(dbRoutes, models.TrafficRoute{
					OrderId:          r.OrderId,
					RouteName:        rt.RouteName,
					DurationMin:      rt.DurationMin,
					DistanceKm:       rt.DistanceKm,
					TollFee:          rt.TollFee,
					Description:      rt.Description,
					IsCurrent:        rt.IsCurrent,
					IsLocked:         false,
					TrafficCondition: rt.TrafficCondition,
					Highlights:       string(hlJSON),
				})
			}
			if err := s.dao.BatchInsertRoutes(dbRoutes); err != nil {
				log.Printf("[交通提醒] 写入路线失败: %v", err)
			}
			// 回填路线ID
			for i := range dbRoutes {
				routes[i].RouteId = int32(dbRoutes[i].ID)
			}
		} else {
			// 已有路线数据，直接转换返回
			routes = convertDBRoutes(existingRoutes)
		}
	}

	// 6. 确定当前路线ID
	currentRouteId := int32(0)
	for _, rt := range routes {
		if rt.IsCurrent {
			currentRouteId = rt.RouteId
			break
		}
	}

	log.Printf("[交通提醒-刷新] orderId=%d city=%s 通知数=%d 路线数=%d locked=%v",
		r.OrderId, r.City, len(notifications), len(routes), routeLocked)

	return &pkg.PushTrafficNotificationResp{
		Code:           200,
		Msg:            "刷新成功",
		Notifications:  notifications,
		Routes:         routes,
		CurrentRouteId: currentRouteId,
		RouteLocked:    routeLocked,
		ServerTime:     nowMs,
		ActionResult:   fmt.Sprintf("已刷新 %s 交通动态，共 %d 条预警，%d 条可选路线", r.City, len(notifications), len(routes)),
	}, nil
}

// ==================== Action: switch_route — 切换路线 ====================

// handleSwitchRoute 处理路线切换请求
func (s *Service) handleSwitchRoute(_ context.Context, r *pkg.PushTrafficNotificationReq, nowMs int64) (*pkg.PushTrafficNotificationResp, error) {
	if s.dao == nil {
		return &pkg.PushTrafficNotificationResp{Code: 500, Msg: "数据库未初始化"}, nil
	}

	// 1. 校验路线ID
	if r.RouteId <= 0 {
		return &pkg.PushTrafficNotificationResp{Code: 400, Msg: "切换路线时 route_id 不能为空"}, nil
	}

	// 2. 设置当前路线
	if err := s.dao.SetCurrentRoute(r.OrderId, uint(r.RouteId)); err != nil {
		return &pkg.PushTrafficNotificationResp{Code: 500, Msg: "切换路线失败: " + err.Error()}, nil
	}

	// 3. 查询路线详情
	targetRoute, err := s.dao.GetRouteById(uint(r.RouteId))
	if err != nil {
		return &pkg.PushTrafficNotificationResp{Code: 500, Msg: "查询路线失败: " + err.Error()}, nil
	}

	// 4. 获取当前所有路线
	allRoutes, _ := s.dao.GetRoutesByOrder(r.OrderId)
	routes := convertDBRoutes(allRoutes)

	// 5. 检查锁定状态
	routeLocked := false
	isLocked, _ := s.dao.IsRouteLocked(r.OrderId)
	routeLocked = isLocked

	log.Printf("[交通提醒-切换] orderId=%d routeId=%d routeName=%s", r.OrderId, r.RouteId, targetRoute.RouteName)

	return &pkg.PushTrafficNotificationResp{
		Code:           200,
		Msg:            "路线切换成功",
		Notifications:  nil,
		Routes:         routes,
		CurrentRouteId: r.RouteId,
		RouteLocked:    routeLocked,
		ServerTime:     nowMs,
		ActionResult:   fmt.Sprintf("已切换到路线「%s」，预计耗时 %d 分钟，距离 %.1f 公里", targetRoute.RouteName, targetRoute.DurationMin, targetRoute.DistanceKm),
	}, nil
}

// ==================== Action: lock_selection — 锁定路线选择 ====================

// handleLockSelection 处理路线锁定请求
func (s *Service) handleLockSelection(_ context.Context, r *pkg.PushTrafficNotificationReq, nowMs int64) (*pkg.PushTrafficNotificationResp, error) {
	if s.dao == nil {
		return &pkg.PushTrafficNotificationResp{Code: 500, Msg: "数据库未初始化"}, nil
	}
	// 1. 校验路线ID
	if r.RouteId <= 0 {
		return &pkg.PushTrafficNotificationResp{Code: 400, Msg: "锁定路线时 route_id 不能为空"}, nil
	}

	// 2. 锁定路线
	if err := s.dao.LockRoute(r.OrderId, uint(r.RouteId)); err != nil {
		return &pkg.PushTrafficNotificationResp{Code: 500, Msg: "锁定路线失败: " + err.Error()}, nil
	}

	// 3. 锁定后获取最新路线数据
	allRoutes, _ := s.dao.GetRoutesByOrder(r.OrderId)
	routes := convertDBRoutes(allRoutes)

	targetRoute, _ := s.dao.GetRouteById(uint(r.RouteId))
	routeName := "未知路线"
	if targetRoute != nil {
		routeName = targetRoute.RouteName
	}

	log.Printf("[交通提醒-锁定] orderId=%d routeId=%d routeName=%s", r.OrderId, r.RouteId, routeName)

	return &pkg.PushTrafficNotificationResp{
		Code:           200,
		Msg:            "路线已锁定",
		Notifications:  nil,
		Routes:         routes,
		CurrentRouteId: r.RouteId,
		RouteLocked:    true,
		ServerTime:     nowMs,
		ActionResult:   fmt.Sprintf("已锁定路线「%s」，不再接收路线切换建议。如需更换路线请先解锁。", routeName),
	}, nil
}

// ==================== 模拟交通事件引擎 ====================

// trafficEventTemplate 交通事件模板定义
type trafficEventTemplate struct {
	notifType   string  // 类型
	titleTmpl   string  // 标题模板（%s=道路/区域名）
	descTempl   string  // 描述模板
	severity    string  // 默认严重程度
	baseDistMin int32   // 基础距离最小值（米）
	baseDistMax int32   // 基础距离最大值（米）
}

// trafficEventPool 各城市的典型交通事件模板库
// 实际生产环境应接入高德/百度交通API获取真实事件
var trafficEventPool = []trafficEventTemplate{
	{models.TrafficTypeAccident, "%s路段发生%s追尾事故", "请减速避让，已通知交警处理。建议查看下方替代路线绕行。", models.TrafficSeverityHigh, 500, 3000},
	{models.TrafficTypeAccident, "%s路口两车剐蹭", "占用左侧车道，现场正在处理中，请小心通过。", models.TrafficSeverityMedium, 200, 1500},
	{models.TrafficTypeCongestion, "%s方向严重拥堵", "当前路段预计通行时间增加15-20分钟，建议切换路线。", models.TrafficSeverityHigh, 800, 5000},
	{models.TrafficTypeCongestion, "%s路段缓行", "车流量较大，通行速度约15km/h，请保持耐心。", models.TrafficSeverityLow, 300, 2000},
	{models.TrafficTypeRoadwork, "%s道路施工占道", "左侧车道封闭施工，预计持续至今日18:00，请提前变道。", models.TrafficSeverityMedium, 500, 3000},
	{models.TrafficTypeLaneChange, "%s路段建议靠右行驶", "前方300米右侧车道更畅通，建议提前向右变道。", models.TrafficSeverityLow, 100, 800},
	{models.TrafficTypeLaneChange, "%s路段建议切换至辅路", "辅路车流量较小，建议从前方匝道驶入辅路。", models.TrafficSeverityLow, 200, 1200},
	{models.TrafficTypeClosure, "%s路段临时交通管制", "因马拉松/大型活动临时封闭，请选择其他路线。", models.TrafficSeverityCritical, 1000, 5000},
}

// cityRoadNames 各核心城市的典型道路名（用于生成逼真的通知标题）
var cityRoadNames = map[string][]string{
	"深圳市": {"深南大道", "北环大道", "滨海大道", "科技南路", "沙河西路", "南海大道", "福华路", "梅观高速", "南坪快速", "宝安大道"},
	"广州市": {"中山大道", "天河路", "黄埔大道", "广州大道", "新港路", "环市路", "白云大道", "广园快速", "内环路", "华南快速"},
	"北京市": {"长安街", "二环路", "三环路", "四环路", "京通快速", "京藏高速", "朝阳路", "中关村大街", "西二旗大街", "望京路"},
	"上海市": {"延安高架", "内环高架", "中环路", "南北高架", "沪闵高架", "浦东大道", "世纪大道", "漕溪北路", "虹桥路", "外环高速"},
	"杭州市": {"文一西路", "天目山路", "莫干山路", "秋石高架", "艮山西路", "江南大道", "丰潭路", "紫之隧道", "之江路", "德胜快速路"},
	"成都市": {"天府大道", "人民南路", "二环路", "三环路", "蜀都大道", "一环路", "红星路", "科华路", "羊犀立交", "绕城高速"},
	"武汉市": {"解放大道", "建设大道", "珞喻路", "雄楚大道", "光谷大道", "武珞路", "长江二桥", "东湖隧道", "水果湖隧道", "二环线"},
}

// cityRouteConfigs 各核心城市预设路线（用于模拟路线推荐）
type cityRouteCfg struct {
	name      string
	durMin    int32
	distKm    float64
	tollFee   int32
	desc      string
	traffic   string
	hls       []string
}

var cityRoutePresets = map[string][]cityRouteCfg{
	"深圳市": {
		{"深南大道→北环大道", 28, 15.2, 0, "走深南大道至科技园，转北环大道到达目的地", models.TrafficCondCongested, []string{"距离最短", "红绿灯少"}},
		{"滨海大道→沙河西路", 32, 17.8, 0, "沿海大道东行，经沙河西路北上至科技园片区", models.TrafficCondSlow, []string{"沿路风景好", "避开拥堵"}},
		{"南坪快速→广深高速", 22, 22.5, 5, "走南坪快速转广深高速，高速直达", models.TrafficCondSmooth, []string{"时间最短", "高速优先", "预计过路费¥5"}},
		{"梅观高速→北环大道", 25, 18.0, 3, "梅观高速转北环大道，途经龙华片区", models.TrafficCondSmooth, []string{"避开市中心", "高速优先"}},
	},
	"广州市": {
		{"黄埔大道→广州大道", 30, 12.5, 0, "沿黄埔大道西行，转广州大道南下", models.TrafficCondSlow, []string{"距离最短"}},
		{"内环路→新港路", 25, 14.0, 0, "走内环路转新港路，快速穿过海珠区", models.TrafficCondCongested, []string{"市中心快速"}},
		{"华南快速→广园快速", 20, 19.5, 8, "走华南快速干线，转广园快速直达", models.TrafficCondSmooth, []string{"时间最短", "高速优先"}},
	},
	"北京市": {
		{"二环路→长安街", 35, 12.0, 0, "沿二环路南下，转长安街西行", models.TrafficCondCongested, []string{"距离最短", "红绿灯多"}},
		{"四环路→京通快速", 25, 18.5, 5, "走四环路转京通快速，高速直达", models.TrafficCondSlow, []string{"避开拥堵路段"}},
		{"京藏高速→五环路", 22, 22.0, 10, "京藏高速转五环路，全程高速", models.TrafficCondSmooth, []string{"时间最短", "高速优先"}},
	},
	"上海市": {
		{"延安高架→内环高架", 28, 13.5, 0, "延安高架东行，转内环高架南下", models.TrafficCondCongested, []string{"距离最短", "高架优先"}},
		{"南北高架→中环路", 25, 16.0, 0, "南北高架转中环路，避开市中心拥堵", models.TrafficCondSlow, []string{"避开拥堵"}},
		{"外环高速→沪闵高架", 20, 21.0, 5, "走外环高速转沪闵高架，高速直达", models.TrafficCondSmooth, []string{"时间最短", "高速优先"}},
	},
}

// simulateTrafficNotifications 模拟生成附近交通通知
// 基于坐标和城市名，在当前位置周边随机生成1~3条交通事件
func simulateTrafficNotifications(lng, lat float64, city string, nowMs int64) []pkg.TrafficNotificationItem {
	var results []pkg.TrafficNotificationItem

	// 获取城市道路名
	roads := cityRoadNames["深圳市"] // 默认深圳
	if r, ok := cityRoadNames[city]; ok {
		roads = r
	}

	// 随机生成1~3条通知
	count := int(nowMs%3 + 1)
	poolSize := len(trafficEventPool)
	roadSize := len(roads)

	for i := 0; i < count; i++ {
		// 注意：必须在 int64 上做取模再转 int，避免 32 位系统上 int(nowMs) 溢出为负数
		tpl := trafficEventPool[int((nowMs+int64(i*7))%int64(poolSize))]
		road := roads[int((nowMs+int64(i*13))%int64(roadSize))]

		// 随机偏模拟坐标（在当前位置附近500~3000米）
		offsetLng := (float64((nowMs+int64(i*31))%500) - 250) / 100000.0
		offsetLat := (float64((nowMs+int64(i*47))%500) - 250) / 100000.0
		eventLng := lng + offsetLng
		eventLat := lat + offsetLat

		// 计算大致距离
		distanceM := int32(200 + int((nowMs+int64(i*17))%2500))

		// 组装标题：道路名 + 事故类型描述
		accidentDesc := []string{"两车", "三车", "轻微", "严重", "连环"}[int((nowMs+int64(i))%5)]
		title := fmt.Sprintf(tpl.titleTmpl, road, accidentDesc)

		results = append(results, pkg.TrafficNotificationItem{
			Id:          0, // 将在 handleRefresh 中回填
			Type:        tpl.notifType,
			Title:       title,
			Description: tpl.descTempl,
			Severity:    tpl.severity,
			Longitude:   eventLng,
			Latitude:    eventLat,
			Timestamp:   nowMs - int64(i*300000), // 每个通知间隔5分钟
			DistanceM:   distanceM,
		})
	}

	return results
}

// simulateRouteOptions 模拟生成可选路线列表
func simulateRouteOptions(orderId int64, _, _ float64, city string) []pkg.TrafficRouteOption {
	var results []pkg.TrafficRouteOption

	presets := cityRoutePresets["深圳市"] // 默认深圳
	if p, ok := cityRoutePresets[city]; ok {
		presets = p
	}

	// 最多返回4条路线
	maxCount := len(presets)
	if maxCount > 4 {
		maxCount = 4
	}

	for i := 0; i < maxCount; i++ {
		cfg := presets[i]
		isCurrent := i == 0 // 第一条为默认当前路线
		results = append(results, pkg.TrafficRouteOption{
			RouteId:          int32(((orderId % 1000) + int64(i)) * 10), // 伪随机ID
			RouteName:        cfg.name,
			DurationMin:      cfg.durMin,
			DistanceKm:       cfg.distKm,
			TollFee:          cfg.tollFee,
			Description:      cfg.desc,
			IsCurrent:        isCurrent,
			TrafficCondition: cfg.traffic,
			Highlights:       cfg.hls,
		})
	}

	return results
}

// convertDBRoutes 将数据库路线记录转换为 API 响应格式
func convertDBRoutes(dbRoutes []models.TrafficRoute) []pkg.TrafficRouteOption {
	var results []pkg.TrafficRouteOption
	for _, r := range dbRoutes {
		var highlights []string
		if r.Highlights != "" {
			_ = json.Unmarshal([]byte(r.Highlights), &highlights)
		}
		if highlights == nil {
			highlights = []string{}
		}

		results = append(results, pkg.TrafficRouteOption{
			RouteId:          int32(r.ID),
			RouteName:        r.RouteName,
			DurationMin:      r.DurationMin,
			DistanceKm:       r.DistanceKm,
			TollFee:          r.TollFee,
			Description:      r.Description,
			IsCurrent:        r.IsCurrent,
			TrafficCondition: r.TrafficCondition,
			Highlights:       highlights,
		})
	}
	return results
}

// ==================== 工具函数 ====================

// _haversineM 使用 Haversine 公式计算两点间距离（米）
// 保留供后续扩展使用（如计算通知距离的精确值）
func _haversineM(lng1, lat1, lng2, lat2 float64) int32 {
	const earthR = 6371000.0 // 地球平均半径（米）

	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2.0 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return int32(earthR * c)
}
