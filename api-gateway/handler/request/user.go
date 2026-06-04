package request

type SmsRequest struct {
	Phone string `form:"Phone" json:"Phone" xml:"Phone"  binding:"required"`
}
type RegisterRequest struct {
	Phone    string `form:"Phone" json:"Phone" xml:"Phone"  binding:"required"`
	Password string `form:"Password" json:"Password" xml:"Password"  binding:"required"`
	Code     string `form:"Code" json:"Code" xml:"Code"  binding:"required"`
}
type LoginRequest struct {
	Phone    string `form:"Phone" json:"Phone" xml:"Phone" `
	Password string `form:"Password" json:"Password" xml:"Password" `
	Code     string `form:"Code" json:"Code" xml:"Code"`
	Type     int    `form:"type" json:"type" xml:"type"`
}
type UpUserRequest struct {
	IsName   string `form:"IsName" json:"IsName" xml:"IsName"  binding:"required"`
	IdCard   string `form:"IdCard" json:"IdCard" xml:"IdCard"  binding:"required"`
	Avatar   string `form:"Avatar" json:"Avatar" xml:"Avatar"  binding:"required"`
	NickName string `form:"NickName" json:"NickName" xml:"NickName"  binding:"required"`
	Id       int    `form:"Id" json:"Id" xml:"Id"  binding:"required"`
}
type RealNameRegisterRequest struct {
	UserId int    `form:"UserId" json:"UserId" xml:"UserId"  binding:"required"`
	IsName string `form:"IsName" json:"IsName" xml:"IsName"  binding:"required"`
	IdCard string `form:"IdCard" json:"IdCard" xml:"IdCard"  binding:"required"`
}
type WeatherRequest struct {
	City string `form:"City" json:"City" xml:"City"  binding:"City"`
}
type SeckillRequest struct {
	Uid int `form:"Uid" json:"Uid" xml:"Uid" `
	Gid int `form:"Gid" json:"Gid" xml:"Gid" `
}

// EmergencyContactRequest 紧急救援请求
type EmergencyContactRequest struct {
	UserId        int     `json:"user_id" binding:"required"`
	OrderNo       string  `json:"order_no"`                          // 关联订单号（可选）
	EmergencyType int     `json:"emergency_type" binding:"required"` // 1-联系客服 2-一键报警
	Latitude      float64 `json:"latitude"`                          // 当前纬度
	Longitude     float64 `json:"longitude"`                         // 当前经度
}

// TripShareRequest 行程分享请求
type TripShareRequest struct {
	UserId  int    `json:"user_id" binding:"required"`
	OrderNo string `json:"order_no" binding:"required"`
}

// RainAdaptionRequest AI出行推荐策略请求（rain_adaption）
// 前台交互接口：用户打开App时请求雨天出行建议
type RainAdaptionRequest struct {
	City      string  `form:"city" json:"city"`            // 城市名称，如"深圳市"（必填）
	Longitude float64 `form:"longitude" json:"longitude"`  // 用户当前经度（可选，用于计算避雨点距离）
	Latitude  float64 `form:"latitude" json:"latitude"`    // 用户当前纬度（可选，用于计算避雨点距离）
}

// ==================== 道路积水上报（report_flooding） ====================

// ReportFloodingRequest 道路积水上报请求
// 类型：前台数据采集接口
// 功能：接收用户上传的照片和坐标，实时触发系统风险评估
// 前端调用：multipart/form-data 方式提交
type ReportFloodingRequest struct {
	UserId      int64   `form:"user_id" json:"user_id"`         // 用户ID（必填，从Form中获取）
	Longitude   float64 `form:"longitude" json:"longitude"`     // 积水点经度（必填，GCJ-02坐标系）
	Latitude    float64 `form:"latitude" json:"latitude"`       // 积水点纬度（必填）
	Description string  `form:"description" json:"description"` // 用户备注描述（可选，如"水深约20cm"）
	City        string  `form:"city" json:"city"`               // 所属城市名称（必填，如"深圳市"）
}
