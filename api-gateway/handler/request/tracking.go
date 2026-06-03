package request

// ReportLocationRequest 司机位置上报请求
// POST /api/v1/tracking/report
type ReportLocationRequest struct {
	DriverId  int     ` form:"driver_id"  json:"driver_id" binding:"required"`
	Longitude float64 `form:"longitude"  json:"longitude" binding:"required"`
	Latitude  float64 `form:"latitude"  json:"latitude" binding:"required"`
	Speed     float64 `form:"speed"  json:"speed"`
	Direction float64 ` form:"direction"  json:"direction"`
	Accuracy  float64 `form:"accuracy"  json:"accuracy"`
	Source    int32   `form:"source"  json:"source"`
	OrderId   int64   ` form:"order_id"  json:"order_id"`
}

// GetLatestLocationRequest 查询司机最新位置请求
// GET /api/v1/tracking/location
type GetLatestLocationRequest struct {
	DriverId int `form:"driver_id" json:"driver_id" binding:"required"`
}

// GetTrackRequest 查询司机轨迹请求
// GET /api/v1/tracking/track
type GetTrackRequest struct {
	DriverId  int   `form:"driver_id" json:"driver_id" binding:"required"`
	StartTime int64 `form:"start_time" json:"start_time"`
	EndTime   int64 `form:"end_time" json:"end_time"`
	Page      int32 `form:"page" json:"page"`
	PageSize  int32 `form:"page_size" json:"page_size"`
}
