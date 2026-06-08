package models

import "gorm.io/gorm"

// 退票取消原因常量
const (
	RefundReasonPersonalPlan  = 1 // 个人计划改变
	RefundReasonDriverLate    = 2 // 司机未按时到达
	RefundReasonDriverContact = 3 // 司机联系不上
	RefundReasonPriceHigh     = 4 // 价格过高
	RefundReasonWrongOrder    = 5 // 误下单
	RefundReasonOther         = 6 // 其他
)

// 退款状态常量
const (
	RefundStatusPending   = 1 // 待审核
	RefundStatusReviewing = 2 // 审核中
	RefundStatusApproved  = 3 // 已通过（待退款）
	RefundStatusRefunding = 4 // 退款中
	RefundStatusSuccess   = 5 // 退款成功
	RefundStatusRejected  = 6 // 审核驳回
	RefundStatusFailed    = 7 // 退款失败
)

// 退票原因描述映射
var RefundReasonDesc = map[int]string{
	RefundReasonPersonalPlan:  "个人计划改变",
	RefundReasonDriverLate:    "司机未按时到达",
	RefundReasonDriverContact: "司机联系不上",
	RefundReasonPriceHigh:     "价格过高",
	RefundReasonWrongOrder:    "误下单",
	RefundReasonOther:         "其他",
}

// Refund 退票申请表（用户提交退票请求，进入自动/人工审核流程）
type Refund struct {
	gorm.Model
	OrderID       int     `gorm:"type:int;comment:订单ID"`
	OrderNo       string  `gorm:"type:varchar(32);comment:订单编号"`
	UserID        int     `gorm:"type:int;comment:用户ID"`
	RefundType    int     `gorm:"type:int;default:1;comment:退款类型 1-全额退款 2-部分退款"`
	RefundAmount  float64 `gorm:"type:decimal(10,2);comment:退款金额"`
	CancelReason  int     `gorm:"type:tinyint;comment:取消原因 1-个人计划改变 2-司机未按时到达 3-司机联系不上 4-价格过高 5-误下单 6-其他"`
	RefundReason  string  `gorm:"type:varchar(500);comment:退款原因描述"`
	RefundStatus  int     `gorm:"type:tinyint;default:1;comment:退款状态 1-待审核 2-审核中 3-已通过 4-退款中 5-退款成功 6-审核驳回 7-退款失败"`
	ReviewComment string  `gorm:"type:varchar(500);comment:审核意见"`
	RefundTime    string  `gorm:"type:varchar(30);comment:退款时间"`
	EstReviewTime string  `gorm:"type:varchar(30);comment:预计审核完成时间"`
}
