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
	City      string  `form:"city" json:"city"`           // 城市名称，如"深圳市"（必填）
	Longitude float64 `form:"longitude" json:"longitude"` // 用户当前经度（可选，用于计算避雨点距离）
	Latitude  float64 `form:"latitude" json:"latitude"`   // 用户当前纬度（可选，用于计算避雨点距离）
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

// ==================== 动态路线/交通提醒（push_traffic_notification） ====================

// PushTrafficNotificationRequest 动态路线/交通提醒请求
// 类型：前台/展示接口
// 功能：在行程中实时预警事故或变道建议，刷新"动态路线面板"并提供交互
// 前端调用：application/json 方式提交（轮询或操作触发）
type PushTrafficNotificationRequest struct {
	UserId    int64   `form:"user_id"  json:"user_id" binding:"required"`    // 用户ID（乘客ID，必填）
	OrderId   int64   `form:"order_id" json:"order_id" binding:"required"`   // 当前订单ID（必填）
	DriverId  int64   `form:"driver_id" json:"driver_id" binding:"required"` // 司机ID（必填）
	Longitude float64 `form:"longitude" json:"longitude" binding:"required"` // 当前经度（必填，GCJ-02）
	Latitude  float64 `form:"latitude" json:"latitude" binding:"required"`   // 当前纬度（必填）
	City      string  `form:"city" json:"city" binding:"required"`           // 当前城市（必填，如"深圳市"）
	Action    string  `form:"action" json:"action" binding:"required"`       // 操作指令：refresh / switch_route / lock_selection
	RouteId   int32   `form:"route_id" json:"route_id"`                      // 路线ID（switch_route/lock_selection时必填）
}

// ==================== 千人千面推荐（recommend） ====================

// RecommendRequest 千人千面推荐请求
// 类型：前台功能接口
// 功能：基于用户画像生成个性化出行推荐（目的地/司机/出行策略）
// 前端调用：application/json 方式提交
type RecommendRequest struct {
	UserId int64 `form:"user_id" json:"user_id" binding:"required"` // 用户ID（必填）
}

// ==================== 人员层级查询（user_hierarchy） ====================

// UserHierarchyRequest 人员层级查询请求
// 类型：后台管理接口
// 功能：根据人员ID查询上三级（父级、祖父级、曾祖父级）和下三级（子级、孙级、曾孙级）
// 前端调用：application/json 方式提交
type UserHierarchyRequest struct {
	UserId uint `form:"user_id" json:"user_id" binding:"required"` // 人员ID（必填）
}

// UserHierarchyV2Request 人员层级查询V2请求（查上两级+下两级）
// 类型：后台管理接口
// 功能：根据用户ID和父ID查询上两级（父级、祖父级）和下两级（子级、孙级）
// 前端调用：application/json 方式提交
type UserHierarchyV2Request struct {
	UserId   uint `form:"user_id" json:"user_id" binding:"required"`     // 当前人员ID（必填）
	ParentId uint `form:"parent_id" json:"parent_id" binding:"required"` // 父级人员ID（必填）
}

// UserHierarchyV2Response 人员上两级+下两级层级查询响应
type UserHierarchyV2Response struct {
	User          *PersonnelInfo  `json:"user"`          // 当前用户
	Parent        *PersonnelInfo  `json:"parent"`        // 父级（第1层）
	Grandparent   *PersonnelInfo  `json:"grandparent"`   // 祖父级（第2层）
	Children      []PersonnelInfo `json:"children"`      // 子级列表（第1层）
	Grandchildren []PersonnelInfo `json:"grandchildren"` // 孙级列表（第2层）
}

// PersonnelInfo 人员层级信息（脱敏返回）
type PersonnelInfo struct {
	ID       uint   `json:"id"`
	UserNo   string `json:"user_no"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Status   int8   `json:"status"`
	ParentID *uint  `json:"parent_id"`
}

// UserHierarchyResponse 人员上三级+下三级层级查询响应
type UserHierarchyResponse struct {
	User             *PersonnelInfo   `json:"user"`               // 当前用户
	Parent           *PersonnelInfo   `json:"parent"`             // 上级（父级，第1层）
	Grandparent      *PersonnelInfo   `json:"grandparent"`        // 上上级（祖父级，第2层）
	GreatGrandparent *PersonnelInfo   `json:"great_grandparent"`  // 上上上级（曾祖父级，第3层）
	Children         []PersonnelInfo  `json:"children"`           // 下级（子级列表，第1层）
	Grandchildren    []PersonnelInfo  `json:"grandchildren"`      // 下下级（孙级列表，第2层）
	GreatGrandchildren []PersonnelInfo `json:"great_grandchildren"` // 下下下级（曾孙级列表，第3层）
}

// ==================== 避雨上车点导航（rain_shelter_pickup） ====================

// RainShelterPickupRequest 避雨上车点推荐请求
// 类型：前台功能接口
// 目的：引导用户前往带雨棚的推荐位置
// 功能：展示推荐点的步行距离、空车数量及专属优惠券
// 前端调用：application/json 方式提交
type RainShelterPickupRequest struct {
	UserId    int64   `form:"user_id"  json:"user_id" binding:"required"`    // 用户ID（必填）
	Longitude float64 `form:"longitude" json:"longitude" binding:"required"` // 当前经度 GCJ-02（必填）
	Latitude  float64 `form:"latitude" json:"latitude" binding:"required"`   // 当前纬度（必填）
	City      string  `form:"city" json:"city" binding:"required"`           // 城市名称（必填，如"深圳市"）
}
