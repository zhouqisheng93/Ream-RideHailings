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
	UserId        int    `form:"user_id" json:"user_id" binding:"required"`
	StartAddress  string `form:"start_address" json:"start_address" binding:"required"`
	EndAddress    string `form:"end_address" json:"end_address" binding:"required"`
	DepartureTime string `form:"departure_time" json:"departure_time" binding:"required"`
	SpecialNeeds  string `form:"special_needs" json:"special_needs"` // 特殊需求（如：需要儿童座椅、携带宠物等）
}
type CompleteOrderRequest struct {
	OrderNo       string `form:"order_no" json:"order_no" xml:"order_no" binding:"required"`
	ActualMeters  int32  `form:"actual_meters" json:"actual_meters" xml:"actual_meters" binding:"required"`
	ActualSeconds int32  `form:"actual_seconds" json:"actual_seconds" xml:"actual_seconds" binding:"required"`
}

// CreateCommentRequest 创建评价请求
type CreateCommentRequest struct {
	OrderID  int    `json:"order_id" binding:"required"`
	OrderNo  string `json:"order_no" binding:"required"`
	UserID   int    `json:"user_id" binding:"required"`
	DriverID int    `json:"driver_id" binding:"required"`
	Role     int    `json:"role" binding:"required"`  // 1-乘客评价司机 2-司机评价乘客
	Score    int    `json:"score" binding:"required"` // 评分 1-5
	Content  string `json:"content"`                  // 评价内容
	Tags     string `json:"tags"`                     // 评价标签
}

// GetCommentsRequest 查询评价请求
type GetCommentsRequest struct {
	OrderID  int `json:"order_id"`  // 按订单查询
	DriverID int `json:"driver_id"` // 按司机查询
	UserID   int `json:"user_id"`   // 按用户查询
	Role     int `json:"role"`      // 按角色过滤 1-乘客评价 2-司机评价
}

// SearchOrdersRequest 订单组合搜索请求
// GET /api/v1/orders?source=1&status=2&start_time=1682899200&end_time=1685491200&plate_no=京A&sort=created_at&order=desc&page=1&page_size=20
type SearchOrdersRequest struct {
	Source    int    `form:"source" json:"source"`         // 订单来源 1-普通打车 2-顺风车
	Status    int    `form:"status" json:"status"`         // 订单状态 1-待接单 2-行程中 3-已完成 4-已取消
	StartTime int64  `form:"start_time" json:"start_time"` // 创建时间起始(Unix秒)
	EndTime   int64  `form:"end_time" json:"end_time"`     // 创建时间截止(Unix秒)
	PlateNo   string `form:"plate_no" json:"plate_no"`     // 车牌号（模糊搜索）
	SortField string `form:"sort" json:"sort"`             // 排序字段
	SortOrder string `form:"order" json:"order"`           // 排序方向 asc/desc
	Page      int32  `form:"page" json:"page"`             // 页码
	PageSize  int32  `form:"page_size" json:"page_size"`   // 每页条数
}

// ==================== 订单聚合统计（GetOrderStats） ====================

// OrderStatsRequest 订单聚合统计请求
// GET /api/v1/orders/stats?source=1&status=0&start_time=1682899200&end_time=1685491200
type OrderStatsRequest struct {
	Source    int32 `form:"source" json:"source"`         // 订单来源（可选，不传则全部）
	Status    int32 `form:"status" json:"status"`         // 订单状态（可选，不传则全部）
	StartTime int64 `form:"start_time" json:"start_time"` // 创建时间起始(Unix秒，可选)
	EndTime   int64 `form:"end_time" json:"end_time"`     // 创建时间截止(Unix秒，可选)
}

// ReDispatchOrderRequest 订单改派请求
// POST /api/v1/orders/{order_id}/re-dispatch
// 注意：订单号来自路径参数 :order_id，不在此结构体中校验
type ReDispatchOrderRequest struct {
	IdempotencyKey string `form:"idempotency_key" json:"idempotency_key" binding:"required"` // 幂等键（客户端生成UUID）

	Reason  int32  `form:"reason" json:"reason" binding:"required"` // 改派原因 1-司机拒单 2-司机超时 3-乘客要求 4-系统调度
	Remark  string `form:"remark" json:"remark"`                    // 备注（可选）
	OrderNo string `form:"order_no" json:"order_no" xml:"order_no"  binding:"required"`
}

// CancelOrderV2Request 取消订单V2 — 支持幂等键 + 取消原因枚举
// PUT /api/v1/orders/{order_id}/cancel
// 注意：OrderNo 来自路径参数 :order_id，不在此结构体中做 binding:"required"
type CancelOrderV2Request struct {
	IdempotencyKey string `form:"idempotency_key" json:"idempotency_key" binding:"required"` // 幂等键（客户端生成UUID）
	CancelReason   int32  `form:"cancel_reason" json:"cancel_reason" binding:"required"`     // 取消原因 1-6
	Remark         string `form:"remark" json:"remark"`                                      // 备注（可选）
	OrderNo        string `form:"order_no" json:"order_no" xml:"order_no"  binding:"required"`
}

// BillCheckRequest 账单核对请求
// GET /api/user/bill/check
type BillCheckRequest struct {
	OrderNo string `form:"order_no" json:"order_no" binding:"required"` // 订单编号
}

// DisputeReportRequest 账单差异反馈（争议上报）请求
// POST /api/driver/dispute/report
type DisputeReportRequest struct {
	OrderNo     string `form:"order_no" json:"order_no" binding:"required"`         // 订单编号
	DisputeType int32  `form:"dispute_type" json:"dispute_type" binding:"required"` // 争议类型 1-里程偏差 2-时长偏差 3-费用计算错误 4-过路费争议 5-夜间费争议 6-其他
	Description string `form:"description" json:"description" binding:"required"`   // 争议描述
}

// PurchaseTicketRequest 购票预订请求
// POST /auth/order/purchase/ticket
type PurchaseTicketRequest struct {
	StartAddress  string  `form:"start_address" json:"start_address" binding:"required"`   // 出发地
	StartLng      float64 `form:"start_lng" json:"start_lng" binding:"required"`           // 出发经度
	StartLat      float64 `form:"start_lat" json:"start_lat" binding:"required"`           // 出发纬度
	EndAddress    string  `form:"end_address" json:"end_address" binding:"required"`       // 目的地
	EndLng        float64 `form:"end_lng" json:"end_lng" binding:"required"`               // 目的经度
	EndLat        float64 `form:"end_lat" json:"end_lat" binding:"required"`               // 目的纬度
	DepartureTime int64   `form:"departure_time" json:"departure_time" binding:"required"` // 发车时间(Unix时间戳)
	BizType       int32   `form:"biz_type" json:"biz_type" binding:"required"`             // 业务类型 1-货车 2-顺风车
	TicketType    int32   `form:"ticket_type" json:"ticket_type"`                           // 票类型 1-单程 2-往返 默认1
	PassengerInfo string  `form:"passenger_info" json:"passenger_info" binding:"required"` // 乘客信息JSON
}

// ApplyRefundRequest 退票申请请求
// POST /auth/order/apply/refund
type ApplyRefundRequest struct {
	OrderNo      string `form:"order_no" json:"order_no" binding:"required"`          // 订单编号
	CancelReason int32  `form:"cancel_reason" json:"cancel_reason" binding:"required"` // 取消原因 1-个人计划改变 2-司机未按时到达 3-司机联系不上 4-价格过高 5-误下单 6-其他
	RefundReason string `form:"refund_reason" json:"refund_reason"`                    // 退款原因补充说明
}

// RefundStatusRequest 退款申请查询请求
// GET /api/user/refund/status
type RefundStatusRequest struct {
	OrderNo string `form:"order_no" json:"order_no" binding:"required"` // 订单编号
}

// GetUserOrderListRequest 用户订单历史记录请求
// POST /auth/order/user/list
type GetUserOrderListRequest struct {
	OrderStatus int32 `form:"order_status" json:"order_status"` // 订单状态 0-全部 1-待接单 2-进行中 3-已完成 4-已取消（默认0）
	Page        int32 `form:"page" json:"page"`                  // 页码，默认1
	PageSize    int32 `form:"page_size" json:"page_size"`        // 每页条数，默认20
}

// DriverBillListRequest 司机收益发票查询请求
// GET /api/driver/bill/list
type DriverBillListRequest struct {
	DateRange string `form:"date_range" json:"date_range" binding:"required"` // 日期范围类型 day/week/month
	StartDate string `form:"start_date" json:"start_date"`                    // 起始日期 2006-01-02
	EndDate   string `form:"end_date" json:"end_date"`                        // 截止日期 2006-01-02
	Page      int32  `form:"page" json:"page"`                                // 页码，默认1
	PageSize  int32  `form:"page_size" json:"page_size"`                      // 每页条数，默认20
}

// UpdateTripStatusRequest 行程状态更新请求
// PUT /auth/order/trip/status
type UpdateTripStatusRequest struct {
	OrderNo      string `form:"order_no" json:"order_no" binding:"required"`          // 订单编号
	TargetStatus int32  `form:"target_status" json:"target_status" binding:"required"` // 目标行程状态 1-前往中 2-载客中 3-已到达 4-行程结束
}
