package request

// ---------- 班次任务 ----------

// CreateShiftTaskRequest 管理员创建班次任务
type CreateShiftTaskRequest struct {
	// RouteID 固定路线ID
	RouteID uint `json:"route_id" binding:"required"`
	// DriverID 被分配的司机ID
	DriverID int `json:"driver_id" binding:"required"`
	// ScheduledDate 排班日期，格式 "2006-01-02"
	ScheduledDate string `json:"scheduled_date" binding:"required"`
	// DepartureTime 发车时间，格式 "HH:mm"
	DepartureTime string `json:"departure_time" binding:"required"`
}

// DriverShiftTaskItem 司机查看自己班次任务的列表项
type DriverShiftTaskItem struct {
	ID             uint   `json:"id"`              // 班次任务ID
	RouteID        uint   `json:"route_id"`        // 固定路线ID
	RouteName      string `json:"route_name"`      // 路线名称（预加载）
	StartAddr      string `json:"start_addr"`      // 起点地址
	EndAddr        string `json:"end_addr"`        // 终点地址
	ScheduledDate  string `json:"scheduled_date"`  // 排班日期
	DepartureTime  string `json:"departure_time"`  // 发车时间
	Status         int    `json:"status"`           // 任务状态
	StationCount   int    `json:"station_count"`    // 总站点数（含起终点）
	CheckedInCount int    `json:"checked_in_count"` // 已签到站点数
}

// StationCheckinItem 站点签到信息
type StationCheckinItem struct {
	ID            uint    `json:"id"`             // 签到记录ID
	StationID     uint    `json:"station_id"`     // 站点ID（route_waypoints.id）
	Seq           int     `json:"seq"`            // 站点顺序号
	StationName   string  `json:"station_name"`   // 站点地址/名称
	Lng           float64 `json:"lng"`            // 经度
	Lat           float64 `json:"lat"`            // 纬度
	IsStart       bool    `json:"is_start"`       // 是否为起点
	IsEnd         bool    `json:"is_end"`         // 是否为终点
	Status        int     `json:"status"`         // 签到状态 1-待到达 2-已到达 3-已跳过
	ActualArrival string  `json:"actual_arrival"` // 实际到达时间（格式化后的字符串）
}

// ShiftTaskDetailResp 班次任务详情响应
type ShiftTaskDetailResp struct {
	ID            uint                 `json:"id"`             // 班次任务ID
	RouteID       uint                 `json:"route_id"`       // 固定路线ID
	RouteName     string               `json:"route_name"`     // 路线名称
	StartAddr     string               `json:"start_addr"`     // 起点地址
	EndAddr       string               `json:"end_addr"`       // 终点地址
	ScheduledDate string               `json:"scheduled_date"` // 排班日期
	DepartureTime string               `json:"departure_time"` // 发车时间
	Status        int                  `json:"status"`         // 任务状态
	StartedAt     string               `json:"started_at"`     // 实际发车时间
	Stations      []StationCheckinItem `json:"stations"`       // 站点列表（按seq排序）
	TotalStations int                  `json:"total_stations"` // 总站点数
	CheckedIn     int                  `json:"checked_in"`     // 已签到数
}

// CheckInStationRequest 站点签到/上报到达请求
type CheckInStationRequest struct {
	// StationID 签到的站点ID（对应 route_waypoints.id）
	StationID uint `json:"station_id" binding:"required"`
	// Lng 签到时的经度
	Lng float64 `json:"lng"`
	// Lat 签到时的纬度
	Lat float64 `json:"lat"`
}
