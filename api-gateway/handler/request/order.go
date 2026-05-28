package request

type OrderPassengerAddRequest struct {
	UserId        int     `form:"user_id" json:"user_id" xml:"user_id"  binding:"required"`
	StatusAddress string  `form:"status_address" json:"status_address" xml:"status_address"  binding:"required"`
	StartLng      float64 `form:"start_lng" json:"start_lng" xml:"start_lng"  binding:"required"`
	StartLat      float64 `form:"start_lat" json:"start_lat" xml:"start_lat"  binding:"required"`
	Distance      int     `form:"distance" json:"distance" xml:"distance"  binding:"required"`
	Duration      int     `form:"duration" json:"duration" xml:"duration"  binding:"required"`
}

type EstimatePriceRequest struct {
	StatusAddress string  `form:"status_address" json:"status_address" xml:"status_address"  binding:"required"`
	StartLng      float64 `form:"start_lng" json:"start_lng" xml:"start_lng"  binding:"required"`
	StartLat      float64 `form:"start_lat" json:"start_lat" xml:"start_lat"  binding:"required"`
	EndAddress    string  `form:"end_address" json:"end_address" xml:"end_address"  binding:"required"`
}

type CreateOrderRequest struct {
	UserId        int     `form:"user_id" json:"user_id" xml:"user_id"  binding:"required"`
	CartId        int     `form:"cart_id" json:"cart_id" xml:"cart_id"  binding:"required"`
	StatusAddress string  `form:"status_address" json:"status_address" xml:"status_address"  binding:"required"`
	StartLng      float64 `form:"start_lng" json:"start_lng" xml:"start_lng"  binding:"required"`
	StartLat      float64 `form:"start_lat" json:"start_lat" xml:"start_lat"  binding:"required"`
	EndAddress    string  `form:"end_address" json:"end_address" xml:"end_address"  binding:"required"`
	EstimatePrice float64 `form:"estimate_price" json:"estimate_price" xml:"estimate_price"  binding:"required"`
}

type GetOngoingOrdersRequest struct {
	//UserId int `form:"user_id" json:"user_id" xml:"user_id"  binding:"required"`
}

type CancelOrderRequest struct {
	OrderNo string `form:"order_no" json:"order_no" xml:"order_no"  binding:"required"`
}

type GetOrderDetailRequest struct {
	OrderNo string `form:"order_no" json:"order_no" xml:"order_no"  binding:"required"`
}

type GetHistoryOrdersRequest struct {
	Page     int `form:"page" json:"page" xml:"page"  binding:"required"`
	PageSize int `form:"page_size" json:"page_size" xml:"page_size"  binding:"required"`
}

type InitiatePaymentRequest struct {
	OrderNo string `form:"order_no" json:"order_no" xml:"order_no"  binding:"required"`
}
type TripPublishRequest struct {
	UserId        int    `json:"user_id" binding:"required"`
	StartAddress  string `json:"start_address" binding:"required"`
	EndAddress    string `json:"end_address" binding:"required"`
	DepartureTime int64  `json:"departure_time" binding:"required"`
}
type CompleteOrderRequest struct {
	OrderNo       string `form:"order_no" json:"order_no" xml:"order_no" binding:"required"`
	ActualMeters  int32  `form:"actual_meters" json:"actual_meters" xml:"actual_meters" binding:"required"`
	ActualSeconds int32  `form:"actual_seconds" json:"actual_seconds" xml:"actual_seconds" binding:"required"`
}
