// Package order — 账单核对/争议上报相关消息定义（手动补充，待protoc重新生成后合并）
package order

// BillCheckReq 账单核对请求
type BillCheckReq struct {
	OrderNo string `json:"order_no"`
	UserId  int64  `json:"user_id"`
}

// BillCheckItem 费用明细条目
type BillCheckItem struct {
	Name   string  `json:"name"`   // 费用名称
	Amount float64 `json:"amount"` // 费用金额
	Desc   string  `json:"desc"`   // 费用说明
}

// BillCheckResp 账单核对响应
type BillCheckResp struct {
	OrderNo       string          `json:"order_no"`        // 订单编号
	UserId        int64           `json:"user_id"`         // 用户ID
	StartAddress  string          `json:"start_address"`   // 行程起点
	EndAddress    string          `json:"end_address"`     // 行程终点
	StartLng      float64         `json:"start_lng"`       // 起点经度
	StartLat      float64         `json:"start_lat"`       // 起点纬度
	EndLng        float64         `json:"end_lng"`         // 终点经度
	EndLat        float64         `json:"end_lat"`         // 终点纬度
	Distance      int32           `json:"distance"`        // 实际行驶里程（米）
	Duration      int32           `json:"duration"`        // 实际行驶时长（秒）
	EstimatePrice float64         `json:"estimate_price"`  // 预估价格
	ActualPrice   float64         `json:"actual_price"`    // 实际价格（应付金额）
	Discount      float64         `json:"discount"`        // 折扣/优惠券抵扣金额
	FeeItems      []*BillCheckItem `json:"fee_items"`      // 费用明细列表
	OrderStatus   int32           `json:"order_status"`    // 订单状态
	PayStatus     int32           `json:"pay_status"`      // 支付状态
	CreatedAt     string          `json:"created_at"`      // 下单时间
	FinishedAt    string          `json:"finished_at"`     // 行程完成时间
	PaidAmount    float64         `json:"paid_amount"`     // 实付金额
	PayTypeDesc   string          `json:"pay_type_desc"`   // 支付方式描述
}

// DisputeReportReq 账单差异反馈（争议上报）请求
type DisputeReportReq struct {
	OrderNo     string `json:"order_no"`     // 订单编号
	DriverId    int64  `json:"driver_id"`    // 司机ID
	DisputeType int32  `json:"dispute_type"` // 争议类型 1-里程偏差 2-时长偏差 3-费用计算错误 4-过路费争议 5-夜间费争议 6-其他
	Description string `json:"description"`  // 争议描述
}

// DisputeReportResp 账单差异反馈（争议上报）响应
type DisputeReportResp struct {
	Code      int32  `json:"code"`       // 状态码 200-成功
	Msg       string `json:"msg"`        // 状态描述
	TicketNo  string `json:"ticket_no"`  // 争议工单编号
	Status    int32  `json:"status"`     // 受理状态 1-待处理 2-处理中 3-已解决 4-已驳回
	CreatedAt string `json:"created_at"` // 工单创建时间
}
