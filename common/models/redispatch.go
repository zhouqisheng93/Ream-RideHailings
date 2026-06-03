package models

import "gorm.io/gorm"

// ReDispatchRecord 改派链路记录 — 记录每次订单改派的完整信息，形成可追溯的改派链
type ReDispatchRecord struct {
	gorm.Model
	OrderID      uint   `gorm:"type:int;index;comment:订单ID" json:"order_id"`
	OrderNo      string `gorm:"type:varchar(100);comment:订单编号" json:"order_no"`
	Round        int    `gorm:"type:int;comment:改派轮次(第几次改派)" json:"round"`
	OldDriverId  int    `gorm:"type:int;default:0;comment:原司机ID(0表示首次分配前)" json:"old_driver_id"`
	OldCarId     int    `gorm:"type:int;default:0;comment:原车辆ID" json:"old_car_id"`
	NewDriverId  int    `gorm:"type:int;default:0;comment:新分配司机ID(后续接单后回填)" json:"new_driver_id"`
	NewCarId     int    `gorm:"type:int;default:0;comment:新分配车辆ID(后续接单后回填)" json:"new_car_id"`
	Reason       int    `gorm:"type:int;comment:改派原因 1-司机拒单 2-司机超时 3-乘客要求 4-系统调度" json:"reason"`
	StatusBefore int    `gorm:"type:int;comment:改派前订单状态" json:"status_before"`
	StatusAfter  int    `gorm:"type:int;comment:改派后订单状态" json:"status_after"`
	Remark       string `gorm:"type:varchar(255);comment:备注" json:"remark"`
}

// GetReDispatchCount 查询某订单历史改派次数
func GetReDispatchCount(db *gorm.DB, orderID uint) (int64, error) {
	var count int64
	err := db.Model(&ReDispatchRecord{}).Where("order_id = ?", orderID).Count(&count).Error
	return count, err
}

// GetLastReDispatch 查询某订单最近一次改派记录
func GetLastReDispatch(db *gorm.DB, orderID uint) (*ReDispatchRecord, error) {
	var record ReDispatchRecord
	err := db.Where("order_id = ?", orderID).Order("round DESC").First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}
