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
