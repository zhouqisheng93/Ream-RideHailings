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
