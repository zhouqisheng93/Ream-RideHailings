package request

import "taxi25k/common/models"

// CreateFixedRouteRequest 创建固定路线
type CreateFixedRouteRequest struct {
	Name      string             `form:"name" json:"name" binding:"required"`
	StartLng  float64            `form:"start_lng" json:"start_lng" binding:"required"`
	StartLat  float64            `form:"start_lat" json:"start_lat" binding:"required"`
	StartAddr string             `form:"start_addr" json:"start_addr"`
	EndLng    float64            `form:"end_lng" json:"end_lng" binding:"required"`
	EndLat    float64            `form:"end_lat" json:"end_lat" binding:"required"`
	EndAddr   string             `form:"end_addr" json:"end_addr"`
	Waypoints []RouteWaypointReq `form:"waypoints" json:"waypoints"`
}

type RouteWaypointReq struct {
	Seq     int     `json:"seq" binding:"required"`
	Lng     float64 `json:"lng" binding:"required"`
	Lat     float64 `json:"lat" binding:"required"`
	Address string  `json:"address"`
}

// UpdateFixedRouteRequest 更新固定路线
type UpdateFixedRouteRequest struct {
	RouteID   uint               `json:"route_id" binding:"required"`
	Name      string             `json:"name"`
	StartLng  float64            `json:"start_lng"`
	StartLat  float64            `json:"start_lat"`
	StartAddr string             `json:"start_addr"`
	EndLng    float64            `json:"end_lng"`
	EndLat    float64            `json:"end_lat"`
	EndAddr   string             `json:"end_addr"`
	Waypoints []RouteWaypointReq `json:"waypoints"`
	Status    int                `json:"status"`
}

// DeleteFixedRouteRequest 删除固定路线
type DeleteFixedRouteRequest struct {
	RouteID uint `json:"route_id" binding:"required"`
}

// AssignRouteRequest 为订单分配固定路线
type AssignRouteRequest struct {
	OrderID  int64 `json:"order_id" binding:"required"`
	RouteID  uint  `json:"route_id" binding:"required"`
	DriverID int   `json:"driver_id" binding:"required"`
}

// FixedRouteDetail 固定路线详情（含途经点）
type FixedRouteDetail struct {
	ID        uint                   `json:"id"`
	Name      string                 `json:"name"`
	StartLng  float64                `json:"start_lng"`
	StartLat  float64                `json:"start_lat"`
	StartAddr string                 `json:"start_addr"`
	EndLng    float64                `json:"end_lng"`
	EndLat    float64                `json:"end_lat"`
	EndAddr   string                 `json:"end_addr"`
	TotalDist int                    `json:"total_dist"`
	Status    int                    `json:"status"`
	Waypoints []models.RouteWaypoint `json:"waypoints"`
	CreatedAt string                 `json:"created_at"`
}

// DriverRouteResponse 当前分配路线响应
type DriverRouteResponse struct {
	AssignmentID     uint                   `json:"assignment_id"`
	RouteID          uint                   `json:"route_id"`
	RouteName        string                 `json:"route_name"`
	StartLng         float64                `json:"start_lng"`
	StartLat         float64                `json:"start_lat"`
	EndLng           float64                `json:"end_lng"`
	EndLat           float64                `json:"end_lat"`
	Waypoints        []models.RouteWaypoint `json:"waypoints"`
	AssignmentStatus int                    `json:"assignment_status"`
}

// ReportRouteProgressRequest 上报路线行驶进度
type ReportRouteProgressRequest struct {
	CurrentLng float64 `json:"current_lng" binding:"required"`
	CurrentLat float64 `json:"current_lat" binding:"required"`
}

// ---------- 线路搜索与详情 ----------

// SearchRouteLinesRequest 搜索可用线路的请求参数
// 乘客通过该接口按关键字模糊搜索启用的固定路线，支持分页
type SearchRouteLinesRequest struct {
	// Keyword 搜索关键字，会同时匹配路线名称(name)、起点地址(start_addr)和终点地址(end_addr)
	// 使用 SQL LIKE 模糊匹配，留空则返回所有启用路线
	Keyword string `json:"keyword" form:"keyword"`

	// Page 当前页码，从1开始，默认值为1
	Page int `json:"page" form:"page"`

	// PageSize 每页返回的线路条数，默认值为10
	PageSize int `json:"page_size" form:"page_size"`
}

// RouteLineItem 线路搜索列表中的单个结果项
// 返回轻量级信息用于列表展示，不包含途经点等详细数据
type RouteLineItem struct {
	ID        uint   `json:"id"`         // 路线唯一标识
	Name      string `json:"name"`       // 路线名称，如"机场快线"
	StartAddr string `json:"start_addr"` // 起点地址描述
	EndAddr   string `json:"end_addr"`   // 终点地址描述
	TotalDist int    `json:"total_dist"` // 路线总里程（米）
	Status    int    `json:"status"`     // 路线状态：1-启用 2-禁用（搜索结果仅含启用路线）
}

// RouteStationInfo 沿途站点详细信息
// 包含站点的坐标、地址，以及与前后站的距离和预计到达时间
// 注意：起点(seq=0)和终点(seq=N+1)也被视为站点，便于前端遍历展示
type RouteStationInfo struct {
	ID            uint    `json:"id"`              // 途经点ID（起点/终点为0）
	Seq           int     `json:"seq"`             // 站点序号，从0开始递增，0=起点，N+1=终点
	Lng           float64 `json:"lng"`             // 站点经度
	Lat           float64 `json:"lat"`             // 站点纬度
	Address       string  `json:"address"`         // 站点地址描述
	ETA           int     `json:"eta"`             // 从起点到该站的预计耗时（秒），基于平均车速30km/h估算
	DistFromPrev  int     `json:"dist_from_prev"`  // 与上一站之间的行驶距离（米），使用Haversine公式计算直线距离
	DistFromStart int     `json:"dist_from_start"` // 从起点到该站的累计行驶距离（米）
}

// RouteLineDetailResp 线路详情完整响应
// 包含路线基本信息、所有沿途站点列表（含ETA）、以及全程预估耗时
type RouteLineDetailResp struct {
	ID        uint               `json:"id"`         // 路线唯一标识
	Name      string             `json:"name"`       // 路线名称
	StartLng  float64            `json:"start_lng"`  // 起点经度
	StartLat  float64            `json:"start_lat"`  // 起点纬度
	StartAddr string             `json:"start_addr"` // 起点地址
	EndLng    float64            `json:"end_lng"`    // 终点经度
	EndLat    float64            `json:"end_lat"`    // 终点纬度
	EndAddr   string             `json:"end_addr"`   // 终点地址
	TotalDist int                `json:"total_dist"` // 路线总里程（米）
	Stations  []RouteStationInfo `json:"stations"`   // 沿途站点列表，包含起点(seq=0)、途经点、终点(seq=N+1)
	TotalETA  int                `json:"total_eta"`  // 全程预计耗时（秒），基于总距离/平均车速计算
}
