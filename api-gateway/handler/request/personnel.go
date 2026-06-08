package request

// ===================== 乘客端请求 =====================

// GetPersonnelDetailRequest 人员详情查询请求
type GetPersonnelDetailRequest struct {
	Id int64 `form:"id" json:"id" binding:"required"`
}

// UpdatePassengerProfileRequest 乘客资料更新请求
type UpdatePassengerProfileRequest struct {
	UserId            int64                `form:"user_id" json:"user_id" binding:"required"`
	Name              string               `form:"name" json:"name"`
	Phone             string               `form:"phone" json:"phone"`
	Email             string               `form:"email" json:"email"`
	CommonAddresses   []CommonAddressReq   `form:"common_addresses" json:"common_addresses"`
	PaymentPreference string               `form:"payment_preference" json:"payment_preference"`
}

// CommonAddressReq 常用地址请求
type CommonAddressReq struct {
	Label   string  `form:"label" json:"label" binding:"required"`
	Address string  `form:"address" json:"address" binding:"required"`
	Lat     float64 `form:"lat" json:"lat"`
	Lng     float64 `form:"lng" json:"lng"`
}

// ===================== 司机端请求 =====================

// SubmitDriverAuthRequest 司机资质提交请求
type SubmitDriverAuthRequest struct {
	DriverId      int64  `form:"driver_id" json:"driver_id" binding:"required"`
	DriverName    string `form:"driver_name" json:"driver_name" binding:"required"`
	IdCardNumber  string `form:"id_card_number" json:"id_card_number" binding:"required"`
	LicenseDetail string `form:"license_detail" json:"license_detail"`
	CarNo         string `form:"car_no" json:"car_no"`
	CarModel      string `form:"car_model" json:"car_model"`
	DriverType    int32  `form:"driver_type" json:"driver_type"`
}

// UpdateDriverStatusRequest 司机状态变更请求
type UpdateDriverStatusRequest struct {
	DriverId      int64 `form:"driver_id" json:"driver_id" binding:"required"`
	CurrentStatus int32 `form:"current_status" json:"current_status" binding:"required"`
}
