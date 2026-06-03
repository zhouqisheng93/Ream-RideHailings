package models

import "gorm.io/gorm"

// Comment 评价表（支持乘客→司机/司机→乘客双向评价）
type Comment struct {
	gorm.Model
	OrderID  int    `gorm:"type:int;index;comment:订单ID" json:"order_id"`
	OrderNo  string `gorm:"type:varchar(32);comment:订单编号" json:"order_no"`
	UserID   int    `gorm:"type:int;index;comment:评价人用户ID" json:"user_id"`
	DriverID int    `gorm:"type:int;index;comment:被评价司机ID(role=1)/评价司机ID(role=2)" json:"driver_id"`
	Role     int    `gorm:"type:tinyint(1);default:1;comment:评价角色 1-乘客评价司机 2-司机评价乘客" json:"role"`
	Score    int    `gorm:"type:int;comment:评分 1-5" json:"score"`
	Content  string `gorm:"type:varchar(255);comment:评价内容" json:"content"`
	Tags     string `gorm:"type:varchar(255);comment:评价标签" json:"tags"`
	Status   int    `gorm:"type:int;default:1;comment:状态 1显示 2隐藏" json:"status"`
}
