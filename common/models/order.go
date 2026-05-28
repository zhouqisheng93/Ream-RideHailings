package models

import "gorm.io/gorm"

type Order struct {
	gorm.Model
	OrderNo       string  `gorm:"type:varchar(100);comment:订单编号" json:"order_no"`
	UserId        int     `gorm:"type:int;comment:用户Id" json:"user_id"`
	DriverId      int     `gorm:"type:int;comment:司机Id" json:"driver_id"`
	CarId         int     `gorm:"type:int;comment:车辆Id" json:"car_id"`
	StatusAddress string  `gorm:"type:varchar(255);comment:出发地" json:"status_address"`
	StartLng      float64 `gorm:"type:decimal(10,6);comment:出发经度" json:"start_lng"`
	EndAddress    string  `gorm:"type:varchar(255);comment:结束地方" json:"end_address"`
	EngLng        float64 `gorm:"type:decimal(10,6);comment:结束经度" json:"eng_lng"`
	EngLat        float64 `gorm:"type:decimal(10,6);comment:结束纬度"  json:"eng_lat"`
	StartLat      float64 `gorm:"type:decimal(10,6);comment:出发纬度"  json:"start_lat"`
	Distance      int     `gorm:"type:int;comment:行程里程（米）" json:"distance"`
	Duration      int     `gorm:"type:int;comment:行程时间（秒）" json:"duration"`
	EstimatePrice float64 `gorm:"type:decimal(10,2);comment:预估价格" json:"estimate_price"`
	ActualPrice   float64 `gorm:"type:decimal(10,2);comment:实际价格" json:"actual_price"`
	OrderStatus   int     `gorm:"type:int;comment:订单状态 1-待接单 2-行程中 3-已完成 4-已取消"`
	PayStatus     int     `gorm:"type:int;comment:支付宝状态 1-待支付 2-已支付 3-取消支付"`
}

type OrderCartDate struct {
	OrderNo       string  `json:"order_no"`
	UserId        int     `json:"user_id"`
	StatusAddress string  `json:"status_address"`
	StartLng      float64 `json:"start_lng"`
	StartLat      float64 `json:"start_lat"`
	EstimatePrice float64 `json:"estimate_price"`
}

func (o *Order) CreateOrder(db *gorm.DB) error {
	return db.Debug().Create(o).Error
}

func (o *Order) FindDateByOrderNo(db *gorm.DB, id int64) error {
	return db.Debug().Where("id = ?", id).Find(o).Error
}

func (o *Order) UpdateOrderStatus(tx *gorm.DB) error {
	return tx.Updates(o).Error
}
