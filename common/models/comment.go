package models

import "gorm.io/gorm"

// Comment 评价表
type Comment struct {
	gorm.Model
	OrderID  int    `gorm:"type:int;comment:订单ID" json:"order_id"`
	OrderNo  string `gorm:"type:varchar(32);comment:订单编号" json:"order_no"`
	UserID   int    `gorm:"type:int;comment:用户ID" json:"user_id"`
	DriverID int    `gorm:"type:int;comment:司机ID" json:"driver_id"`
	Score    int    `gorm:"type:int;comment:评分 1-5" json:"score"`
	Content  string `gorm:"type:varchar(255);comment:评价内容" json:"content"`
	Tags     string `gorm:"type:varchar(255);comment:评价标签" json:"tags"`
	Status   int    `gorm:"type:int;comment:状态 1显示 2隐藏" json:"status"`
}
