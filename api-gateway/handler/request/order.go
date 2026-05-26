package request

// TripPublishRequest 行程发布请求体
type TripPublishRequest struct {
	UserId        int    `json:"user_id" binding:"required"`
	StartAddress  string `json:"start_address" binding:"required"`  // 起点地址文本
	EndAddress    string `json:"end_address" binding:"required"`    // 终点地址文本
	DepartureTime int64  `json:"departure_time" binding:"required"` // 出发时间戳
}
