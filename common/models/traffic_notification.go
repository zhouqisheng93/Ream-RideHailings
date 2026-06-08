// Package models 动态路线/交通提醒数据模型（traffic_notification / traffic_route）
// 用于存储行程中的交通预警记录及可选路线数据
package models

import "gorm.io/gorm"

// TrafficNotification 交通预警通知记录表
// 用于在前端“动态路线面板”中展示实时交通事件
type TrafficNotification struct {
	gorm.Model
	UserId      int64   `gorm:"type:bigint;index:idx_traffic_user;not null;comment:用户ID（乘客）" json:"user_id"`
	OrderId     int64   `gorm:"type:bigint;index:idx_traffic_order;not null;comment:关联订单ID" json:"order_id"`
	DriverId    int64   `gorm:"type:bigint;index:idx_traffic_driver;not null;comment:司机ID" json:"driver_id"`
	NotifType   string  `gorm:"type:varchar(20);index:idx_traffic_type;not null;comment:通知类型(accident/lane_change/congestion/roadwork/closure)" json:"notif_type"`
	Title       string  `gorm:"type:varchar(255);not null;comment:通知标题" json:"title"`
	Description string  `gorm:"type:varchar(1000);comment:通知详细描述" json:"description"`
	Severity    string  `gorm:"type:varchar(10);not null;default:'low';comment:严重程度(low/medium/high/critical)" json:"severity"`
	Longitude   float64 `gorm:"type:decimal(10,6);not null;comment:事件发生经度(GCJ-02)" json:"longitude"`
	Latitude    float64 `gorm:"type:decimal(10,6);not null;comment:事件发生纬度(GCJ-02)" json:"latitude"`
	DistanceM   int32   `gorm:"type:int;default:0;comment:距离当前位置(米)" json:"distance_m"`
	City        string  `gorm:"type:varchar(50);index:idx_traffic_city;not null;comment:所属城市" json:"city"`
	PushStatus  int     `gorm:"type:tinyint;default:1;comment:推送状态 1-已推送 2-已读 3-已过期" json:"push_status"`
}

// TableName 自定义表名
func (TrafficNotification) TableName() string {
	return "traffic_notifications"
}

// TrafficRoute 可选替代路线表
// 存储与订单绑定的备选路线，供用户“切换路线”时选择
type TrafficRoute struct {
	gorm.Model
	OrderId          int64   `gorm:"type:bigint;index:idx_route_order;not null;comment:关联订单ID" json:"order_id"`
	RouteName        string  `gorm:"type:varchar(100);not null;comment:路线名称" json:"route_name"`
	DurationMin      int32   `gorm:"type:int;default:0;comment:预计耗时(分钟)" json:"duration_min"`
	DistanceKm       float64 `gorm:"type:decimal(6,2);default:0;comment:总距离(公里)" json:"distance_km"`
	TollFee          int32   `gorm:"type:int;default:0;comment:预计过路费(元)" json:"toll_fee"`
	Description      string  `gorm:"type:varchar(500);comment:路线简要描述" json:"description"`
	IsCurrent        bool    `gorm:"type:tinyint(1);default:0;comment:是否为当前选中路线" json:"is_current"`
	IsLocked         bool    `gorm:"type:tinyint(1);default:0;comment:是否已锁定(锁定后不再推荐切换)" json:"is_locked"`
	TrafficCondition string  `gorm:"type:varchar(20);default:'smooth';comment:交通状况(smooth/slow/congested/jammed)" json:"traffic_condition"`
	Highlights       string  `gorm:"type:varchar(500);comment:路线亮点标签JSON数组" json:"highlights"`
}

// TableName 自定义表名
func (TrafficRoute) TableName() string {
	return "traffic_routes"
}

// ==================== 交通通知类型常量 ====================

const (
	TrafficTypeAccident   = "accident"    // 交通事故
	TrafficTypeLaneChange = "lane_change" // 变道建议
	TrafficTypeCongestion = "congestion"  // 拥堵预警
	TrafficTypeRoadwork   = "roadwork"    // 道路施工
	TrafficTypeClosure    = "closure"     // 道路封闭/临时管制
)

// ==================== 严重程度常量 ====================

const (
	TrafficSeverityLow      = "low"      // 低风险
	TrafficSeverityMedium   = "medium"   // 中风险
	TrafficSeverityHigh     = "high"     // 高风险
	TrafficSeverityCritical = "critical" // 严重/紧急
)

// ==================== 交通状况常量 ====================

const (
	TrafficCondSmooth    = "smooth"    // 畅通
	TrafficCondSlow      = "slow"      // 缓行
	TrafficCondCongested = "congested" // 拥堵
	TrafficCondJammed    = "jammed"    // 严重拥堵
)

// ==================== 操作指令常量 ====================

const (
	TrafficActionRefresh      = "refresh"       // 刷新动态路线面板
	TrafficActionSwitchRoute  = "switch_route"  // 切换到指定路线
	TrafficActionLockSelection = "lock_selection" // 锁定当前路线选择
)

// TrafficSeverityLabels 严重程度中文标签
var TrafficSeverityLabels = map[string]string{
	TrafficSeverityLow:      "低",
	TrafficSeverityMedium:   "中",
	TrafficSeverityHigh:     "高",
	TrafficSeverityCritical: "紧急",
}

// TrafficTypeLabels 通知类型中文标签
var TrafficTypeLabels = map[string]string{
	TrafficTypeAccident:   "交通事故",
	TrafficTypeLaneChange: "变道建议",
	TrafficTypeCongestion: "拥堵预警",
	TrafficTypeRoadwork:   "道路施工",
	TrafficTypeClosure:    "道路封闭",
}

// TrafficCondLabels 交通状况中文标签
var TrafficCondLabels = map[string]string{
	TrafficCondSmooth:    "畅通",
	TrafficCondSlow:      "缓行",
	TrafficCondCongested: "拥堵",
	TrafficCondJammed:    "严重拥堵",
}
