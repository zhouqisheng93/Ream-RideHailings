package models

import (
	"time"

	"gorm.io/gorm"
)

// 固定路线状态常量
const (
	RouteStatusActive   = 1 // 启用
	RouteStatusInactive = 2 // 禁用
)

// 路线分配状态常量
const (
	AssignStatusInProgress = 1 // 进行中
	AssignStatusCompleted  = 2 // 已完成
	AssignStatusDeviated   = 3 // 已偏离
)

// FixedRoute 固定路线（管理端设定）
type FixedRoute struct {
	gorm.Model
	Name        string    `gorm:"size:100;not null;comment:路线名称" json:"name"`
	Description string    `gorm:"size:500;comment:路线描述" json:"description"`
	StartLng    float64   `gorm:"type:decimal(10,6);not null;comment:起始点经度" json:"start_lng"`
	StartLat    float64   `gorm:"type:decimal(10,6);not null;comment:起始点纬度" json:"start_lat"`
	StartAddr   string    `gorm:"size:255;comment:起始点地址" json:"start_addr"`
	EndLng      float64   `gorm:"type:decimal(10,6);not null;comment:终点经度" json:"end_lng"`
	EndLat      float64   `gorm:"type:decimal(10,6);not null;comment:终点纬度" json:"end_lat"`
	EndAddr     string    `gorm:"size:255;comment:终点地址" json:"end_addr"`
	TotalDist   int       `gorm:"default:0;comment:总里程(米)" json:"total_dist"`
	Status      int       `gorm:"type:tinyint;default:1;comment:状态 1-启用 2-禁用" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Waypoints   []RouteWaypoint `gorm:"foreignKey:RouteID" json:"waypoints,omitempty"`
}

func (FixedRoute) TableName() string { return "fixed_routes" }

// RouteWaypoint 路线途经点
type RouteWaypoint struct {
	ID      uint    `gorm:"primaryKey" json:"id"`
	RouteID uint    `gorm:"index;not null;comment:关联路线ID" json:"route_id"`
	Seq     int     `gorm:"not null;comment:途经点顺序" json:"seq"`
	Lng     float64 `gorm:"type:decimal(10,6);not null;comment:经度" json:"lng"`
	Lat     float64 `gorm:"type:decimal(10,6);not null;comment:纬度" json:"lat"`
	Address string  `gorm:"size:255;comment:地址描述" json:"address"`
}

func (RouteWaypoint) TableName() string { return "route_waypoints" }

// RouteAssignment 路线分配记录
type RouteAssignment struct {
	gorm.Model
	OrderID     int64      `gorm:"index;not null;comment:订单ID" json:"order_id"`
	DriverID    int        `gorm:"index;not null;comment:司机ID" json:"driver_id"`
	RouteID     uint       `gorm:"index;not null;comment:固定路线ID" json:"route_id"`
	Status      int        `gorm:"type:tinyint;default:1;comment:状态 1-进行中 2-已完成 3-已偏离" json:"status"`
	StartedAt   *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (RouteAssignment) TableName() string { return "route_assignments" }
