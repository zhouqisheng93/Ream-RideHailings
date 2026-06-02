package models

import "time"

// SafetyEvent 安全事件表
type SafetyEvent struct {
	ID          uint    `gorm:"primarykey"`
	UserID      uint    `gorm:"index:idx_user_id;not null;comment:用户ID"`
	OrderNo     string  `gorm:"type:varchar(100);comment:关联订单号"`
	EventType   int     `gorm:"type:tinyint(1);not null;comment:事件类型 1-联系客服 2-一键报警"`
	Latitude    float64 `gorm:"type:decimal(10,6);comment:事发纬度"`
	Longitude   float64 `gorm:"type:decimal(10,6);comment:事发经度"`
	Status      int     `gorm:"type:tinyint(1);default:1;comment:处理状态 1-待处理 2-已处理"`
	Description string  `gorm:"type:varchar(500);comment:事件描述"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TableName 自定义表名
func (SafetyEvent) TableName() string {
	return "safety_events"
}

// 安全事件类型常量
