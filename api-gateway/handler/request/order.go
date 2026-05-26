package request

type OrderPassengerAddRequest struct {
	UserId        int     `form:"user_id" json:"user_id" xml:"user_id"  binding:"required"`
	StatusAddress string  `form:"status_address" json:"status_address" xml:"status_address"  binding:"required"`
	StartLng      float64 `form:"start_lng" json:"start_lng" xml:"start_lng"  binding:"required"`
	StartLat      float64 `form:"start_lat" json:"start_lat" xml:"start_lat"  binding:"required"`
	Distance      int     `form:"distance" json:"distance" xml:"distance"  binding:"required"`
	Duration      int     `form:"duration" json:"duration" xml:"duration"  binding:"required"`
}
