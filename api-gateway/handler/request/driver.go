package request

// 司机注册
type DriverRegisterRequest struct {
	UserId        int    `form:"UserId"        json:"UserId"        xml:"UserId"        binding:"required"`
	Name          string `form:"Name"           json:"Name"           xml:"Name"           binding:"required"`
	Phone         string `form:"Phone"          json:"Phone"          xml:"Phone"          binding:"required"`
	IdCard        string `form:"IdCard"        json:"IdCard"        xml:"IdCard"        binding:"required"`
	DriverLicense string `form:"DriverLicense" json:"DriverLicense" xml:"DriverLicense" binding:"required"`
	CarId         int    `form:"CarId"         json:"CarId"         xml:"CarId"         binding:"required"`
	CarNo         string `form:"CarNo"         json:"CarNo"         xml:"CarNo"         binding:"required"`
	CarType       int    `form:"CarType"       json:"CarType"       xml:"CarType"       binding:"required"`
}
type DriverAuditRequest struct {
	DriverId int `form:"DriverId"        json:"DriverId"        xml:"DriverId"        binding:"required"`

	Status int `form:"Status"       json:"Status"       xml:"Status"       binding:"required"`
}

// 司机位置更新请求
type DriverUpdateLocationRequest struct {
	DriverId   int     `form:"DriverId"   json:"DriverId"   xml:"DriverId"   binding:"required"`
	CurrentLng float64 `form:"CurrentLng" json:"CurrentLng" xml:"CurrentLng" binding:"required"`
	CurrentLat float64 `form:"CurrentLat" json:"CurrentLat" xml:"CurrentLat" binding:"required"`
}

// 司机列表查询请求
type DriverListRequest struct {
	Page     int    `form:"Page"     json:"Page"     xml:"Page"`
	PageSize int    `form:"PageSize" json:"PageSize" xml:"PageSize"`
	Name     string `form:"Name"     json:"Name"     xml:"Name"`
	Phone    string `form:"Phone"    json:"Phone"    xml:"Phone"`
	Status   int    `form:"Status"   json:"Status"   xml:"Status"`
}

// CarRegisterRequest 车辆备案请求
type CarRegisterRequest struct {
	DriverId int    `form:"driver_id"  json:"driver_id"  binding:"required"`
	PlateNo  string `form:"plate_no"   json:"plate_no"   binding:"required"`
	CarBrand string `form:"car_brand"  json:"car_brand"  binding:"required"`
	CarModel string `form:"car_model"  json:"car_model"  binding:"required"`
	CarColor string `form:"car_color"  json:"car_color"`
	CarYear  int    `form:"car_year"   json:"car_year"`
	SeatNum  int    `form:"seat_num"   json:"seat_num"`
	CarType  int    `form:"car_type"   json:"car_type"`
}

// ComplianceAuditRequest 合规审核请求
type ComplianceAuditRequest struct {
	DriverId     int    `json:"driver_id"     binding:"required"`
	AuditAction  int    `json:"audit_action"  binding:"required"` // 1-提交审核 2-审核通过 3-审核驳回
	RejectReason string `json:"reject_reason"`
}

// ComplianceStatusRequest 合规状态查询请求
type ComplianceStatusRequest struct {
	DriverId int `json:"driver_id" binding:"required"`
}

// TriggerRemindRequest 手动触发到期提醒请求
type TriggerRemindRequest struct {
	Scope    string `json:"scope"     binding:"required"` // all:全量扫描, driver:指定司机
	DriverId int    `json:"driver_id"`                    // scope=driver时必填
}

// ==================== 司机路线变更通知（update_driver_route_notification） ====================

// DriverRouteNotificationRequest 司机路线变更通知请求
// 类型：司机端核心功能接口
// 功能：实时向司机提供最新的路线变更建议，防止误入积水区
type DriverRouteNotificationRequest struct {
	DriverId     int64   `form:"driver_id"  json:"driver_id" binding:"required"`         // 驾驶员ID（必填）
	CurrentLng   float64 `form:"current_lng"  json:"current_lng" binding:"required"`     // 当前经度（必填，GCJ-02坐标系）
	CurrentLat   float64 `form:"current_lat"  json:"current_lat" binding:"required"`     // 当前纬度（必填）
	ObstacleType string  `form:"obstacle_type"  json:"obstacle_type" binding:"required"` // 障碍物类型：accident/flooding/roadwork/closure
	City         string  `form:"city"  json:"city" binding:"required"`                   // 所在城市（必填，如"深圳市"）
}

// ==================== 紧急标准验证（verify_emergency_standards） ====================

// EmergencyVerifyRequest 紧急标准验证请求
// 类型：司机端安全验证接口
// 功能：在极端天气下强制核验车辆及权限
type EmergencyVerifyRequest struct {
	DriverId               int64  `form:"driver_id"  json:"driver_id" binding:"required"`                    // 驾驶员ID（必填）
	VehicleDriveType       string `form:"vehicle_drive_type" json:"vehicle_drive_type" binding:"required"`   // 车辆驱动类型：4WD/FWD/RWD（必填）
	EmergencySuppliesReady bool   `form:"emergency_supplies_ready" json:"emergency_supplies_ready"`          // 应急物资是否储备（必填）
	WeatherAlertLevel      string `form:"weather_alert_level" json:"weather_alert_level" binding:"required"` // 天气预警等级：red/orange/yellow（必填）
	City                   string `form:"city" json:"city" binding:"required"`                               // 所在城市（必填）
}
