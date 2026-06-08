// Package models 避雨上车点数据模型
// 用于持久化推荐上车点、用户查询历史及优惠券领取记录
package models

import (
	"gorm.io/gorm"
)

// RainShelterPickupPoint 避雨上车点推荐记录表
// 记录系统推荐的避雨上车点信息，用于用户反馈与数据分析
type RainShelterPickupPoint struct {
	gorm.Model
	UserId             int64   `gorm:"column:user_id;type:bigint;not null;index:idx_user_id;comment:用户ID" json:"user_id"`
	OrderId            int64   `gorm:"column:order_id;type:bigint;default:0;comment:关联订单ID" json:"order_id"`
	PointId            int32   `gorm:"column:point_id;type:int;not null;comment:上车点编号" json:"point_id"`
	PointName          string  `gorm:"column:point_name;type:varchar(128);not null;comment:上车点名称" json:"point_name"`
	Longitude          float64 `gorm:"column:longitude;type:decimal(10,7);not null;comment:经度" json:"longitude"`
	Latitude           float64 `gorm:"column:latitude;type:decimal(10,7);not null;comment:纬度" json:"latitude"`
	WalkingDistanceM   int32   `gorm:"column:walking_distance_m;type:int;default:0;comment:步行距离(米)" json:"walking_distance_m"`
	WalkingDurationMin int32   `gorm:"column:walking_duration_min;type:int;default:0;comment:步行耗时(分钟)" json:"walking_duration_min"`
	AvailableCars      int32   `gorm:"column:available_cars;type:int;default:0;comment:附近空车数" json:"available_cars"`
	HasShelter         bool    `gorm:"column:has_shelter;type:tinyint(1);default:1;comment:是否有雨棚" json:"has_shelter"`
	ShelterType        string  `gorm:"column:shelter_type;type:varchar(32);default:covered;comment:雨棚类型" json:"shelter_type"`
	CouponTitle        string  `gorm:"column:coupon_title;type:varchar(128);default:'';comment:优惠券标题" json:"coupon_title"`
	CouponCode         string  `gorm:"column:coupon_code;type:varchar(64);default:'';comment:优惠券兑换码" json:"coupon_code"`
	City               string  `gorm:"column:city;type:varchar(64);not null;index:idx_city;comment:城市名称" json:"city"`
	PushStatus         int     `gorm:"column:push_status;type:tinyint;default:1;comment:推送状态 1-已推送 2-已查看" json:"push_status"`
}

// TableName 自定义表名
func (RainShelterPickupPoint) TableName() string {
	return "rain_shelter_pickup_points"
}
