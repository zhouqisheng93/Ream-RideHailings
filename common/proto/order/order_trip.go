// Package order — 行程状态更新相关消息定义（手动补充，待protoc重新生成后合并）
package order

// UpdateTripStatusReq 行程状态更新请求
// PUT /auth/order/trip/status
type UpdateTripStatusReq struct {
	OrderNo      string `json:"order_no"`      // 订单编号
	TargetStatus int32  `json:"target_status"` // 目标行程状态 1-前往中 2-载客中 3-已到达 4-行程结束
	DriverId     int64  `json:"driver_id"`     // 司机ID
}

// UpdateTripStatusResp 行程状态更新响应
type UpdateTripStatusResp struct {
	Code          int32  `json:"code"`           // 状态码 200-成功
	Msg           string `json:"msg"`            // 状态描述
	Success       bool   `json:"success"`        // 状态更新成功标志
	OrderNo       string `json:"order_no"`       // 订单编号
	CurrentStatus int32  `json:"current_status"` // 当前行程状态
	NextAction    string `json:"next_action"`    // 下一步操作指引
}
