// Package order — 手动补充的消息定义（待protoc重新生成后合并）
package order

// GetUserOrderListReq 用户订单历史记录请求
type GetUserOrderListReq struct {
	UserId      int64 `json:"user_id"`      // 用户ID
	OrderStatus int32 `json:"order_status"` // 订单状态筛选 0-全部 1-待接单 2-进行中 3-已完成 4-已取消
	Page        int32 `json:"page"`         // 页码
	PageSize    int32 `json:"page_size"`    // 每页条数
}

// GetUserOrderListResp 用户订单历史记录响应
type GetUserOrderListResp struct {
	Code     int32        `json:"code"`      // 状态码 200-成功
	Msg      string       `json:"msg"`       // 状态描述
	Orders   []*OrderInfo `json:"orders"`    // 订单列表
	Total    int64        `json:"total"`     // 总记录数
	Page     int32        `json:"page"`      // 当前页码
	PageSize int32        `json:"page_size"` // 每页条数
}

// PurchaseTicketReq 购票预订请求
type PurchaseTicketReq struct {
	StartAddress  string  `json:"start_address"`  // 出发地
	StartLng      float64 `json:"start_lng"`       // 出发经度
	StartLat      float64 `json:"start_lat"`       // 出发纬度
	EndAddress    string  `json:"end_address"`     // 目的地
	EndLng        float64 `json:"end_lng"`         // 目的经度
	EndLat        float64 `json:"end_lat"`         // 目的纬度
	DepartureTime int64   `json:"departure_time"`  // 发车时间(Unix时间戳)
	BizType       int32   `json:"biz_type"`        // 业务类型 1-货车 2-顺风车
	TicketType    int32   `json:"ticket_type"`     // 票类型 1-单程 2-往返
	PassengerInfo string  `json:"passenger_info"`  // 乘客信息JSON
	UserId        int64   `json:"user_id"`         // 用户ID
}

// PurchaseTicketResp 购票预订响应
type PurchaseTicketResp struct {
	Code           int32   `json:"code"`             // 状态码 200-成功
	Msg            string  `json:"msg"`              // 状态描述
	OrderNo        string  `json:"order_no"`         // 订单编号
	TicketNo       string  `json:"ticket_no"`        // 票号
	TicketPrice    float64 `json:"ticket_price"`     // 票价（支付项目经费）
	EstArrivalTime int64   `json:"est_arrival_time"` // 预计到达时间(Unix时间戳)
	TicketStatus   int32   `json:"ticket_status"`    // 票状态 1-未使用
	PayUrl         string  `json:"pay_url"`          // 支付链接
}

// ApplyRefundReq 退票申请请求
type ApplyRefundReq struct {
	OrderNo      string `json:"order_no"`      // 订单编号
	UserId       int64  `json:"user_id"`       // 用户ID
	CancelReason int32  `json:"cancel_reason"` // 取消原因 1-个人计划改变 2-司机未按时到达 3-司机联系不上 4-价格过高 5-误下单 6-其他
	RefundReason string `json:"refund_reason"` // 退款原因补充说明
}

// ApplyRefundResp 退票申请响应
type ApplyRefundResp struct {
	Code          int32  `json:"code"`            // 状态码 200-成功
	Msg           string `json:"msg"`             // 状态描述
	RefundId      int64  `json:"refund_id"`       // 退票申请记录ID
	RefundStatus  int32  `json:"refund_status"`   // 退款状态 1-待审核 2-审核中 3-已通过 4-退款中 5-退款成功 6-审核驳回 7-退款失败
	EstReviewTime string `json:"est_review_time"` // 预计审核完成时间
}

// GetRefundStatusReq 退款申请查询请求
type GetRefundStatusReq struct {
	OrderNo string `json:"order_no"` // 订单编号
	UserId  int64  `json:"user_id"`  // 用户ID
}

// GetRefundStatusResp 退款申请查询响应
type GetRefundStatusResp struct {
	Code         int32   `json:"code"`           // 状态码 200-成功
	Msg          string  `json:"msg"`            // 状态描述
	OrderNo      string  `json:"order_no"`       // 订单编号
	RefundAmount float64 `json:"refund_amount"`  // 退款金额
	RefundType   int32   `json:"refund_type"`    // 退款类型 1-全额退款 2-部分退款
	RefundStatus int32   `json:"refund_status"`  // 退款状态 1-待审核 2-审核中 3-已通过 4-退款中 5-退款成功 6-审核驳回 7-退款失败
	RefundReason string  `json:"refund_reason"`  // 退款原因描述
	RefundWay    string  `json:"refund_way"`     // 原路返还方式（支付宝/微信支付/银行卡等）
	RefundTime   string  `json:"refund_time"`    // 退款完成时间
	ReviewComment string `json:"review_comment"` // 审核意见
	ApplyTime    string  `json:"apply_time"`     // 申请时间
	EstReviewTime string `json:"est_review_time"` // 预计审核完成时间
	CancelReason int32   `json:"cancel_reason"`  // 取消原因枚举
}
