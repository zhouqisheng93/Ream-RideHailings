package models

import "gorm.io/gorm"

// TrackingRecord 司机位置轨迹记录（冷数据 — MySQL 持久化存储）
type TrackingRecord struct {
	gorm.Model
	DriverId   int     `gorm:"type:int;index:idx_tracking_driver_time;comment:司机ID" json:"driver_id"`
	OrderId    int     `gorm:"type:int;default:0;comment:关联订单ID" json:"order_id"`
	Longitude  float64 `gorm:"type:decimal(10,6);comment:经度" json:"longitude"`
	Latitude   float64 `gorm:"type:decimal(10,6);comment:纬度" json:"latitude"`
	Speed      float64 `gorm:"type:decimal(6,2);default:0;comment:速度 km/h" json:"speed"`
	Direction  float64 `gorm:"type:decimal(5,1);default:0;comment:方向角 0-360" json:"direction"`
	Accuracy   float64 `gorm:"type:decimal(6,2);default:0;comment:GPS精度 米" json:"accuracy"`
	Source     int     `gorm:"type:tinyint;default:1;comment:位置来源 1-GPS 2-基站 3-WiFi" json:"source"`
	ReportTime int64   `gorm:"type:bigint;index:idx_tracking_driver_time;comment:上报时间戳(毫秒)" json:"report_time"`
}
