package models

import (
	"time"
)

// DriverDocument 司机证件表
type DriverDocument struct {
	ID           uint      `gorm:"primarykey"`
	DriverID     uint      `gorm:"index:idx_driver_id;not null;comment:司机ID"`
	DocType      string    `gorm:"type:varchar(50);not null;comment:证件类型(driver_license/vehicle_license/vehicle_inspection/insurance/id_card_front/id_card_back)"`
	FileURL      string    `gorm:"type:varchar(500);not null;comment:文件访问URL"`
	FileName     string    `gorm:"type:varchar(200);comment:原始文件名"`
	FileSize     int64     `gorm:"comment:文件大小(字节)"`
	Status       int       `gorm:"type:tinyint(1);default:1;comment:状态 1-待审核 2-审核通过 3-审核不通过"`
	RejectReason string    `gorm:"type:varchar(500);comment:驳回原因"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// TableName 自定义表名
func (DriverDocument) TableName() string {
	return "driver_documents"
}

// 证件类型常量
const (
	DocTypeDriverLicense  = "driver_license"   // 驾驶证
	DocTypeVehicleLicense = "vehicle_license"  // 行驶证
	DocTypeVehicleInsp    = "vehicle_inspection" // 车辆年检
	DocTypeInsurance      = "insurance"         // 保险单
	DocTypeIDCardFront    = "id_card_front"     // 身份证正面
	DocTypeIDCardBack     = "id_card_back"      // 身份证反面
)

// 状态常量
const (
	DocStatusPending   = 1 // 待审核
	DocStatusApproved  = 2 // 审核通过
	DocStatusRejected  = 3 // 审核不通过
)
