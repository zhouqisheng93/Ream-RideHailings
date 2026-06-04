package request

import "taxi25k/common/models"

// CreateFixedRouteRequest 创建固定路线
type CreateFixedRouteRequest struct {
	Name      string             `json:"name" binding:"required"`
	StartLng  float64            `json:"start_lng" binding:"required"`
	StartLat  float64            `json:"start_lat" binding:"required"`
	StartAddr string             `json:"start_addr"`
	EndLng    float64            `json:"end_lng" binding:"required"`
	EndLat    float64            `json:"end_lat" binding:"required"`
	EndAddr   string             `json:"end_addr"`
	Waypoints []RouteWaypointReq `json:"waypoints"`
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
	OrderID int64 `json:"order_id" binding:"required"`
	RouteID uint  `json:"route_id" binding:"required"`
	DriverID int  `json:"driver_id" binding:"required"`
}

// FixedRouteDetail 固定路线详情（含途经点）
type FixedRouteDetail struct {
	ID        uint                 `json:"id"`
	Name      string               `json:"name"`
	StartLng  float64              `json:"start_lng"`
	StartLat  float64              `json:"start_lat"`
	StartAddr string               `json:"start_addr"`
	EndLng    float64              `json:"end_lng"`
	EndLat    float64              `json:"end_lat"`
	EndAddr   string               `json:"end_addr"`
	TotalDist int                  `json:"total_dist"`
	Status    int                  `json:"status"`
	Waypoints []models.RouteWaypoint `json:"waypoints"`
	CreatedAt string               `json:"created_at"`
}

// DriverRouteResponse 当前分配路线响应
type DriverRouteResponse struct {
	AssignmentID  uint                 `json:"assignment_id"`
	RouteID       uint                 `json:"route_id"`
	RouteName     string               `json:"route_name"`
	StartLng      float64              `json:"start_lng"`
	StartLat      float64              `json:"start_lat"`
	EndLng        float64              `json:"end_lng"`
	EndLat        float64              `json:"end_lat"`
	Waypoints     []models.RouteWaypoint `json:"waypoints"`
	AssignmentStatus int               `json:"assignment_status"`
}

// ReportRouteProgressRequest 上报路线行驶进度
type ReportRouteProgressRequest struct {
	CurrentLng float64 `json:"current_lng" binding:"required"`
	CurrentLat float64 `json:"current_lat" binding:"required"`
}
