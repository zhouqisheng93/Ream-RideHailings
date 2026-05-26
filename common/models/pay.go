package models

import "gorm.io/gorm"

// Payment 支付表
type Payment struct {
	gorm.Model
	OrderID      int     `gorm:"type:int;comment:订单ID" json:"order_id"`
	OrderNo      string  `gorm:"type:varchar(32);comment:订单编号" json:"order_no"`
	UserID       int     `gorm:"type:int;comment:用户ID" json:"user_id"`
	DriverID     int     `gorm:"type:int;comment:司机ID" json:"driver_id"`
	TotalAmount  float64 `gorm:"type:decimal(10,2);comment:订单总金额" json:"total_amount"`
	PayAmount    float64 `gorm:"type:decimal(10,2);comment:实际支付金额" json:"pay_amount"`
	PayType      int     `gorm:"type:int;comment:支付方式 1微信 2支付宝 3余额" json:"pay_type"`
	TradeNo      string  `gorm:"type:varchar(64);comment:第三方交易号" json:"trade_no"`
	PayStatus    int     `gorm:"type:int;comment:支付状态 0待支付 1成功 2失败 3退款" json:"pay_status"`
	PlatformFee  float64 `gorm:"type:decimal(10,2);comment:平台抽成" json:"platform_fee"`
	DriverIncome float64 `gorm:"type:decimal(10,2);comment:司机收入" json:"driver_income"`
}
