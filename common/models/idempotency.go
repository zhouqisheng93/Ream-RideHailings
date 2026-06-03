package models

import "gorm.io/gorm"

// IdempotencyLog 幂等审计表 — 记录每次取消订单等关键操作，防止重复提交
type IdempotencyLog struct {
	gorm.Model
	IdempotencyKey string `gorm:"type:varchar(64);uniqueIndex;comment:幂等键（客户端生成的UUID）" json:"idempotency_key"`
	OrderID        uint   `gorm:"type:int;index;comment:订单ID" json:"order_id"`
	OrderNo        string `gorm:"type:varchar(100);comment:订单编号" json:"order_no"`
	UserId         int    `gorm:"type:int;comment:操作人ID" json:"user_id"`
	Action         string `gorm:"type:varchar(50);comment:操作类型（如cancel_order）" json:"action"`
	Reason         int    `gorm:"type:int;comment:取消原因 1-行程有变 2-等待太久 3-司机联系不上 4-价格过高 5-误下单 6-其他" json:"reason"`
	Remark         string `gorm:"type:varchar(255);comment:备注" json:"remark"`
	PrevStatus     int    `gorm:"type:int;comment:操作前订单状态" json:"prev_status"`
	NewStatus      int    `gorm:"type:int;comment:操作后订单状态" json:"new_status"`
	Result         int    `gorm:"type:int;default:1;comment:操作结果 0-失败 1-成功" json:"result"`
	ErrorMsg       string `gorm:"type:varchar(500);comment:错误信息（失败时记录）" json:"error_msg"`
}

// KeyExists 检查幂等键是否已存在（防止重复提交）
func KeyExists(db *gorm.DB, key string) bool {
	var count int64
	db.Model(&IdempotencyLog{}).Where("idempotency_key = ?", key).Count(&count)
	return count > 0
}
