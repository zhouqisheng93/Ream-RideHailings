package models

import "gorm.io/gorm"

// 争议类型常量
const (
	DisputeTypeMileage    = 1 // 里程偏差
	DisputeTypeDuration   = 2 // 时长偏差
	DisputeTypeCalc       = 3 // 费用计算错误
	DisputeTypeToll       = 4 // 过路费争议
	DisputeTypeNight      = 5 // 夜间费争议
	DisputeTypeOther      = 6 // 其他
)

// 争议受理状态常量
const (
	DisputeStatusPending    = 1 // 待处理
	DisputeStatusProcessing = 2 // 处理中
	DisputeStatusResolved   = 3 // 已解决
	DisputeStatusRejected   = 4 // 已驳回
)

// Controversy 司机争议表 — 账单差异反馈工单
type Controversy struct {
	gorm.Model
	UserID      int    `gorm:"type:int;comment:司机用户ID"`
	OrderNo     string `gorm:"type:varchar(100);comment:关联订单号"`
	TicketNo    string `gorm:"type:varchar(100);comment:争议工单编号"`
	DisputeType int    `gorm:"type:tinyint;default:1;comment:争议类型 1-里程偏差 2-时长偏差 3-费用计算错误 4-过路费争议 5-夜间费争议 6-其他"`
	Content     string `gorm:"type:varchar(500);comment:争议内容"`
	Status      int    `gorm:"type:tinyint(1);default:1;comment:处理状态 1-待处理 2-处理中 3-已解决 4-已驳回"`
	Solution    string `gorm:"type:varchar(500);comment:解决方案"`
}
