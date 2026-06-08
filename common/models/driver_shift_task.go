package models

import (
	"time"

	"gorm.io/gorm"
)

// 班次任务状态常量
const (
	ShiftTaskPending   = 1 // 待执行
	ShiftTaskInProgress = 2 // 进行中
	ShiftTaskCompleted = 3 // 已完成
	ShiftTaskCancelled = 4 // 已取消
)

// 站点签到状态常量
const (
	CheckInPending  = 1 // 待到达
	CheckInArrived  = 2 // 已到达
	CheckInSkipped  = 3 // 已跳过
)

// DriverShiftTask 班次任务（管理员给司机分配的固定班次）
// 一条记录代表一个司机在某天某时执行某条固定路线
type DriverShiftTask struct {
	gorm.Model
	// RouteID 关联的固定路线ID
	RouteID uint `gorm:"index;not null;comment:固定路线ID" json:"route_id"`
	// DriverID 被分配的司机ID
	DriverID int `gorm:"index;not null;comment:司机ID" json:"driver_id"`
	// ScheduledDate 排班日期，格式 "2006-01-02"
	ScheduledDate string `gorm:"type:date;not null;comment:排班日期" json:"scheduled_date"`
	// DepartureTime 发车时间，格式 "HH:mm"
	DepartureTime string `gorm:"type:varchar(10);comment:发车时间 如 08:30" json:"departure_time"`
	// Status 任务状态：1-待执行 2-进行中 3-已完成 4-已取消
	Status int `gorm:"type:tinyint;default:1;comment:状态 1-待执行 2-进行中 3-已完成 4-已取消" json:"status"`
	// StartedAt 实际发车时间（司机点击"开始执行"时记录）
	StartedAt *time.Time `gorm:"comment:实际发车时间" json:"started_at"`
	// CompletedAt 实际完成时间（所有站点签到完成后自动标记）
	CompletedAt *time.Time `gorm:"comment:实际完成时间" json:"completed_at"`

	// Route 预加载关联路线（gorm:"foreignKey:RouteID"）
	Route FixedRoute `gorm:"foreignKey:RouteID" json:"route,omitempty"`
}

func (DriverShiftTask) TableName() string {
	return "driver_shift_tasks"
}

// StationCheckIn 站点签到记录
// 每条记录对应一个班次任务中的一个站点，记录实际到达时间
type StationCheckIn struct {
	gorm.Model
	// ShiftTaskID 关联的班次任务ID
	ShiftTaskID uint `gorm:"index;not null;comment:班次任务ID" json:"shift_task_id"`
	// StationID 站点ID（对应 route_waypoints.id）
	StationID uint `gorm:"not null;comment:站点ID(路线途经点ID)" json:"station_id"`
	// Seq 站点在路线中的顺序号（按路线途经点顺序排列）
	Seq int `gorm:"not null;comment:站点顺序号" json:"seq"`
	// StationName 站点地址名称
	StationName string `gorm:"size:255;comment:站点名称/地址" json:"station_name"`
	// Lng 站点经度
	Lng float64 `gorm:"type:decimal(10,6);comment:站点经度" json:"lng"`
	// Lat 站点纬度
	Lat float64 `gorm:"type:decimal(10,6);comment:站点纬度" json:"lat"`
	// IsStart 是否为起点（seq=0）
	IsStart bool `gorm:"default:false;comment:是否为起点" json:"is_start"`
	// IsEnd 是否为终点（seq=last）
	IsEnd bool `gorm:"default:false;comment:是否为终点" json:"is_end"`
	// ActualArrival 实际到达时间（司机到达站点时记录）
	ActualArrival *time.Time `gorm:"comment:实际到达时间" json:"actual_arrival"`
	// Status 签到状态：1-待到达 2-已到达 3-已跳过
	Status int `gorm:"type:tinyint;default:1;comment:状态 1-待到达 2-已到达 3-已跳过" json:"status"`
}

func (StationCheckIn) TableName() string {
	return "station_check_ins"
}
