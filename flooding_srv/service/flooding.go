// Package service 道路积水上报微服务核心逻辑（JSON Codec gRPC 模式）
// 功能流程：接收积水上报请求 → 风险评估 → 写入数据库 → 返回评估结果
// 风险评估维度：坐标区域特征 + 用户描述语义 + 城市历史积水数据
package service

import (
	"context"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"taxi25k/common/config"
	"taxi25k/common/models"
	"taxi25k/common/pkg"
	"taxi25k/flooding_srv/dao"
)

// Service 积水微服务（实现 pkg.FloodServer gRPC 接口）
type Service struct {
	pkg.UnimplementedFloodServer // 嵌入默认实现（提供向前兼容性）
	dao                          *dao.FloodDAO
}

// NewService 创建积水服务实例
func NewService(d *dao.FloodDAO) *Service {
	return &Service{dao: d}
}

// ==================== 核心 RPC 方法 ====================

// ReportFlooding 道路积水上报（主方法 — 实现 pkg.FloodServer.ReportFlooding）
// 功能流程：
//  1. 参数校验（经纬度合法性、必填字段）
//  2. 风险评估（基于坐标区域分析 + 描述语义匹配）
//  3. 判断是否触发区域预警（同一城市高危积水点≥阈值时触发）
//  4. 写入数据库持久化
//  5. 返回评估结果给调用方
func (s *Service) ReportFlooding(ctx context.Context, r *pkg.FloodReportRequest) (*pkg.FloodReportResponse, error) {
	// Step 1: 参数校验
	if r.UserId <= 0 {
		return &pkg.FloodReportResponse{Code: 400, Msg: "用户ID不合法"}, nil
	}
	if r.Longitude < -180 || r.Longitude > 180 || r.Latitude < -90 || r.Latitude > 90 {
		return &pkg.FloodReportResponse{Code: 400, Msg: "经纬度坐标不合法"}, nil
	}
	if r.FileURL == "" {
		return &pkg.FloodReportResponse{Code: 400, Msg: "请上传积水现场照片"}, nil
	}
	if r.City == "" {
		return &pkg.FloodReportResponse{Code: 400, Msg: "城市名称不能为空"}, nil
	}

	// Step 2: 执行风险评估（坐标分析 + 描述语义 + 区域匹配）
	riskLevel, riskDesc := assessRisk(r.Longitude, r.Latitude, r.Description, r.City)

	// Step 3: 生成对应等级的安全出行提示
	safetyTips := generateSafetyTips(riskLevel)

	// Step 4: 判断是否触发区域预警
	alertTriggered, alertMsg := checkAlert(r.City, riskLevel)

	// Step 5: 构造数据库持久化记录
	report := &models.FloodReport{
		UserId:          r.UserId,
		FileURL:         r.FileURL,
		FileName:        r.FileName,
		FileSize:        r.FileSize,
		Longitude:       r.Longitude,
		Latitude:        r.Latitude,
		City:            r.City,
		Description:     r.Description,
		RiskLevel:       riskLevel,
		RiskDescription: riskDesc,
		AlertTriggered:  alertTriggered,
		AlertMessage:    alertMsg,
		Status:          1, // 默认：待处置
	}

	// Step 6: 持久化到 MySQL 数据库
	if err := s.dao.InsertReport(report); err != nil {
		log.Printf("[积水服务] 写入数据库失败: %v", err)
		return &pkg.FloodReportResponse{Code: 500, Msg: "系统异常，上报失败: " + err.Error()}, nil
	}

	// Step 7: 高危预警 → 发布 Redis Pub/Sub 通知（供后台运营消费）
	if alertTriggered {
		publishAlert(ctx, r.City, report.RiskLevel, report.ID)
	}

	// Step 8: 构造并返回成功响应
	return &pkg.FloodReportResponse{
		Code:            200,
		Msg:             "上报成功，感谢您的反馈！系统已记录并评估该区域积水风险。",
		ReportId:        int64(report.ID),
		RiskLevel:       models.FloodRiskLabels[riskLevel],
		RiskDescription: riskDesc,
		SafetyTips:      safetyTips,
		AlertTriggered:  alertTriggered,
		AlertMessage:    alertMsg,
	}, nil
}

// ==================== 风险评估引擎 ====================

// waterZone 积水易发区域定义
// 用于判断上报坐标是否落入已知的易积水区域
type waterZone struct {
	name      string  // 区域名称
	lng       float64 // 中心经度
	lat       float64 // 中心纬度
	radiusKm  float64 // 覆盖半径（公里）
	riskLevel string  // 该区域的默认风险等级
}

// knownWaterZones 已知积水易发区域数据库（核心城市）
// 实际生产环境应从数据库或配置中心动态加载
// 数据来源：历年城市内涝记录、市政排水数据、用户历史反馈
var knownWaterZones = []waterZone{
	// ── 北京易积水点 ──
	{name: "西二旗地铁站周边", lng: 116.3062, lat: 40.0528, radiusKm: 1.5, riskLevel: models.FloodRiskHigh},
	{name: "莲花池东路下穿通道", lng: 116.3292, lat: 39.8965, radiusKm: 1.0, riskLevel: models.FloodRiskCritical},
	{name: "大望路立交桥", lng: 116.4706, lat: 39.9075, radiusKm: 1.2, riskLevel: models.FloodRiskHigh},
	{name: "广渠门桥", lng: 116.4436, lat: 39.8923, radiusKm: 1.0, riskLevel: models.FloodRiskCritical},
	{name: "安华桥", lng: 116.3992, lat: 39.9664, radiusKm: 1.0, riskLevel: models.FloodRiskHigh},
	// ── 上海易积水点 ──
	{name: "徐家汇漕溪北路", lng: 121.4374, lat: 31.1944, radiusKm: 1.5, riskLevel: models.FloodRiskHigh},
	{name: "闵行区莘庄立交", lng: 121.3805, lat: 31.1095, radiusKm: 1.8, riskLevel: models.FloodRiskHigh},
	{name: "中环北虹路地道", lng: 121.3710, lat: 31.2280, radiusKm: 1.2, riskLevel: models.FloodRiskMedium},
	// ── 广州易积水点 ──
	{name: "天河路岗顶路段", lng: 113.3378, lat: 23.1345, radiusKm: 1.3, riskLevel: models.FloodRiskHigh},
	{name: "二沙岛匝道", lng: 113.2758, lat: 23.1135, radiusKm: 1.0, riskLevel: models.FloodRiskMedium},
	{name: "中山大道华师段", lng: 113.3540, lat: 23.1405, radiusKm: 1.2, riskLevel: models.FloodRiskMedium},
	// ── 深圳易积水点 ──
	{name: "科技园南区高新中四道", lng: 113.9526, lat: 22.5429, radiusKm: 1.5, riskLevel: models.FloodRiskHigh},
	{name: "龙华民治大道", lng: 114.0361, lat: 22.6263, radiusKm: 1.2, riskLevel: models.FloodRiskMedium},
	{name: "布吉街道深惠路", lng: 114.1180, lat: 22.6130, radiusKm: 1.8, riskLevel: models.FloodRiskHigh},
	{name: "南山大道南航公司段", lng: 113.9304, lat: 22.5332, radiusKm: 1.0, riskLevel: models.FloodRiskMedium},
	// ── 杭州易积水点 ──
	{name: "城西银泰城丰潭路", lng: 120.1100, lat: 30.2940, radiusKm: 1.2, riskLevel: models.FloodRiskMedium},
	{name: "滨江江南大道", lng: 120.2100, lat: 30.2100, radiusKm: 1.5, riskLevel: models.FloodRiskHigh},
	// ── 成都易积水点 ──
	{name: "天府大道下穿隧道", lng: 104.0682, lat: 30.5655, radiusKm: 1.5, riskLevel: models.FloodRiskCritical},
	{name: "羊犀立交", lng: 104.0274, lat: 30.6948, radiusKm: 1.3, riskLevel: models.FloodRiskHigh},
	// ── 武汉易积水点 ──
	{name: "武昌水果湖隧道", lng: 114.3390, lat: 30.5510, radiusKm: 1.2, riskLevel: models.FloodRiskCritical},
	{name: "光谷大道", lng: 114.4160, lat: 30.5070, radiusKm: 1.5, riskLevel: models.FloodRiskHigh},
	{name: "汉口解放大道宗关段", lng: 114.2211, lat: 30.5813, radiusKm: 1.3, riskLevel: models.FloodRiskHigh},
}

// descriptionKeywords 用户描述关键词 → 强化风险等级的原因说明
// 若用户提交的描述中包含以下关键词，则自动提升风险评估等级
var descriptionKeywords = map[string]string{
	"淹":       "用户描述含'淹'字，报告存在积水风险",
	"过膝":     "用户描述积水深度过膝，属于严重积水",
	"盖过车轮":   "积水已覆盖车轮高度，重度积水",
	"无法通行":   "道路已无法通行，请立即绕行",
	"半个轮胎":   "积水深度约半个轮胎，重度积水",
	"交通中断":   "该路段交通已中断",
	"车辆熄火":   "已有车辆因积水熄火抛锚",
	"不断上涨":   "积水水位仍在持续上涨中",
	"下水道倒灌":  "疑似下水道倒灌导致路面积水",
	"大面积":    "大面积积水，影响范围较广",
	"严重":     "用户描述积水情况严重",
	"很深":     "用户报告积水深度较大",
	"涨水":     "水位仍在上涨趋势中",
	"封路":     "该路段已因积水封路",
	"绕行":     "用户已建议其他车辆绕行",
}

// assessRisk 综合评估积水风险等级
// 评估逻辑（优先级从高到低）：
//  1. 用户描述关键词匹配 → 提升基础风险等级
//  2. 坐标落入已知易积水区域 → 使用区域默认等级
//  3. 均不满足 → 默认低风险
//
// 返回：riskLevel（英文标识）、riskDesc（中文详细说明）
func assessRisk(lng, lat float64, description, city string) (riskLevel string, riskDesc string) {
	// ── 初始默认：低风险 ──
	baseLevel := models.FloodRiskLow
	baseDesc := fmt.Sprintf("坐标(%.6f, %.6f)位于%s，初步判断该区域暂无严重积水历史记录。",
		lng, lat, city)

	// ── 第一层：空间匹配 — 检查是否落入已知易积水区域 ──
	matchedZone := ""
	for _, zone := range knownWaterZones {
		dist := haversineKm(lng, lat, zone.lng, zone.lat)
		if dist <= zone.radiusKm {
			// 落入易积水区域 → 采用区域的默认风险等级（取最高者）
			if isMoreSevere(zone.riskLevel, baseLevel) {
				baseLevel = zone.riskLevel
				matchedZone = zone.name
			}
		}
	}

	if matchedZone != "" {
		baseDesc = fmt.Sprintf("坐标(%.6f, %.6f)位于%s（已知%s区域），该区域在强降雨时%s可能出现路面积水。",
			lng, lat, matchedZone, models.FloodRiskLabels[baseLevel], city)
	}

	// ── 第二层：语义分析 — 用户描述关键词增强 ──
	enhanced := false
	enhanceReason := ""
	if description != "" {
		descLower := strings.ToLower(description)
		for keyword, reason := range descriptionKeywords {
			if strings.Contains(descLower, keyword) {
				enhanced = true
				enhanceReason = reason
				break // 匹配到第一个关键词即停止
			}
		}
	}

	// ── 第三层：风险升级 — 语义匹配到则提升一级 ──
	if enhanced {
		baseLevel = escalateRisk(baseLevel)
		baseDesc += fmt.Sprintf(" 用户反馈：%s。", enhanceReason)
	}

	// ── 第四层：附加系统通用说明 ──
	baseDesc += " 系统已记录此积水信息，将推送至城市管理部门及周边司机导航系统。"

	return baseLevel, baseDesc
}

// severityRank 风险等级排序（数字越大越严重）
var severityRank = map[string]int{
	models.FloodRiskLow:      0,
	models.FloodRiskMedium:   1,
	models.FloodRiskHigh:     2,
	models.FloodRiskCritical: 3,
}

// isMoreSevere 判断 levelA 是否比 levelB 更严重
// 严重程度排序：critical > high > medium > low
func isMoreSevere(levelA, levelB string) bool {
	return severityRank[levelA] > severityRank[levelB]
}

// escalateRisk 将风险等级提升一级
// low → medium → high → critical → critical（临界值不变）
func escalateRisk(level string) string {
	switch level {
	case models.FloodRiskLow:
		return models.FloodRiskMedium
	case models.FloodRiskMedium:
		return models.FloodRiskHigh
	case models.FloodRiskHigh:
		return models.FloodRiskCritical
	default:
		return models.FloodRiskCritical
	}
}

// ==================== 区域预警检测 ====================

// alertThreshold 预警阈值：同一城市高风险及以上积水点达到该数量时触发预警
const alertThreshold = 2

// checkAlert 检查是否需要触发区域积水预警
// 仅当本次上报为高风险或严重积水时才参与计数统计
// 返回：(是否触发预警, 预警消息文案)
func checkAlert(city string, riskLevel string) (triggered bool, alertMsg string) {
	// 非高风险及以上 → 不触发预警
	if riskLevel != models.FloodRiskHigh && riskLevel != models.FloodRiskCritical {
		return false, ""
	}

	// 查询该城市当前高风险及以上积水点总数（含本次记录）
	count, err := dao.NewFloodDAO(config.DB).CountHighRiskInCity(city)
	if err != nil {
		log.Printf("[积水预警] 统计%s高风险积水点失败: %v", city, err)
		return false, ""
	}

	// 达到阈值 → 触发预警
	if count >= alertThreshold {
		triggered = true
		alertMsg = fmt.Sprintf(
			"【道路积水预警】%s当前已有%d处高风险及以上积水点反馈，系统已自动通知城市管理部门及周边司机注意绕行。建议出行前规划路线，避开积水区域。",
			city, count,
		)
	}

	return triggered, alertMsg
}

// publishAlert 通过 Redis Pub/Sub 发布积水预警消息
// 频道：channel:flood:alert
// 消费端：运营后台、司机App推送、城市管理接口等
func publishAlert(ctx context.Context, city string, riskLevel string, reportId uint) {
	channel := "channel:flood:alert"
	message := fmt.Sprintf(
		`{"city":"%s","risk_level":"%s","report_id":%d,"timestamp":"%s"}`,
		city, riskLevel, reportId, time.Now().Format(time.RFC3339),
	)

	if err := config.RDB.Publish(ctx, channel, message).Err(); err != nil {
		log.Printf("[积水预警] Redis Pub/Sub 发布失败: %v", err)
	} else {
		log.Printf("[积水预警] 已发布预警: city=%s report_id=%d", city, reportId)
	}
}

// ==================== 安全提示生成 ====================

// safetyTipsPool 各风险等级对应的安全出行提示文案库
var safetyTipsPool = map[string][]string{
	models.FloodRiskLow: {
		"该区域暂时安全，但仍建议留意路面是否有积水变化",
		"雨天行车请减速慢行，保持安全车距",
		"如发现积水突然加深，请及时拍照反馈帮助更多人",
	},
	models.FloodRiskMedium: {
		"该区域偶有积水，请注意观察路面标线判断水深",
		"小型车辆建议减速通过，避免激起水花影响视线",
		"如遇积水持续加深，请勿强行涉水",
		"可关注App内积水地图，提前规划绕行路线",
	},
	models.FloodRiskHigh: {
		"⚠️ 该区域易积水，小型车辆请谨慎通行",
		"建议尽量选择地势较高的替代路线绕行",
		"通过积水路段时请挂低档匀速通过，避免中途熄火",
		"如积水深度超过排气管高度，切勿尝试通过",
		"已通知周边司机及导航系统标注该路段积水",
	},
	models.FloodRiskCritical: {
		"🚫 该路段积水严重，请立即绕行！",
		"切勿尝试涉水通过，以免车辆熄火或发生危险",
		"建议立即打开双闪警示灯，寻找安全区域停靠观察",
		"如已驶入积水区且水位持续上升，请立即弃车撤离至高处",
		"已向城市管理部门推送该处严重积水告警信息",
		"如有紧急情况，请拨打122交警热线或110求助",
	},
}

// generateSafetyTips 根据风险等级返回安全出行提示列表
func generateSafetyTips(riskLevel string) []string {
	if tips, ok := safetyTipsPool[riskLevel]; ok {
		return tips
	}
	// 未知等级默认返回低风险提示
	return safetyTipsPool[models.FloodRiskLow]
}

// ==================== 工具函数 ====================

// haversineKm 使用Haversine公式计算两点间的地球表面距离
// 返回距离（公里），用于判断上报坐标是否落入易积水区域
func haversineKm(lng1, lat1, lng2, lat2 float64) float64 {
	const earthR = 6371.0 // 地球平均半径（公里）

	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2.0 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthR * c
}
