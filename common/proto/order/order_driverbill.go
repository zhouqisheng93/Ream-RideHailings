// Package order — 司机收益发票查询相关消息定义（手动补充，待protoc重新生成后合并）
package order

// DriverBillListReq 司机收益发票查询请求
// GET /api/driver/bill/list
type DriverBillListReq struct {
	DriverId  int64  `json:"driver_id"`  // 司机ID
	DateRange string `json:"date_range"` // 日期范围类型 day/week/month
	StartDate string `json:"start_date"` // 起始日期 2006-01-02（日/周/月模式下的起始日期）
	EndDate   string `json:"end_date"`   // 截止日期 2006-01-02（日/周/月模式下的截止日期，为空则取StartDate对应的周期）
	Page      int32  `json:"page"`       // 页码，默认1
	PageSize  int32  `json:"page_size"`  // 每页条数，默认20，最大100
}

// DriverBillItem 司机交易记录条目
type DriverBillItem struct {
	OrderNo       string  `json:"order_no"`        // 订单号
	Amount        float64 `json:"amount"`          // 订单金额（司机收入）
	PlatformFee   float64 `json:"platform_fee"`    // 平台抽成
	DriverIncome  float64 `json:"driver_income"`   // 司机实收
	FinishTime    string  `json:"finish_time"`     // 订单完成时间
	SettleStatus  int32   `json:"settle_status"`   // 结算状态 1-待结算 2-已结算 3-结算失败
	SettleStatusDesc string `json:"settle_status_desc"` // 结算状态中文描述
	StartAddress  string  `json:"start_address"`   // 起点
	EndAddress    string  `json:"end_address"`     // 终点
}

// DriverBillListResp 司机收益发票查询响应
type DriverBillListResp struct {
	Code       int32             `json:"code"`        // 状态码 200-成功
	Msg        string            `json:"msg"`         // 状态描述
	List       []*DriverBillItem `json:"list"`        // 交易记录列表
	Total      int64             `json:"total"`       // 总记录数
	TotalIncome float64          `json:"total_income"` // 期间总收入
	TotalFee   float64           `json:"total_fee"`   // 期间总平台抽成
	TotalAmount float64          `json:"total_amount"` // 期间总流水
	Page       int32             `json:"page"`        // 当前页码
	PageSize   int32             `json:"page_size"`   // 每页条数
}
