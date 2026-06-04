package models

import "gorm.io/gorm"

type Car struct {
	gorm.Model
	DriverId          int    `gorm:"type:int;comment:司机Id" json:"driver_id"`
	PlateNo           string `gorm:"type:varchar(20);comment:车牌号（京A8888）" json:"plate_no"`
	CarBrand          string `gorm:"type:varchar(50);comment:车牌品牌（大众/丰田）" json:"car_brand"`
	CarModel          string `gorm:"type:varchar(50);comment:车辆型号 （卡罗兰/汉EV）" json:"car_model"`
	CarColor          string `gorm:"type:varchar(50);comment:车辆颜色" json:"car_color"`
	CarYear           int    `gorm:"type:int;comment:车辆出厂年份" json:"car_year"`
	CarType           int    `gorm:"type:int;comment:车辆类型 1-快车 -2专车 3-出租车" json:"car_type"`
	SeatNum           int    `gorm:"type:int;comment:座位数（5座/7座" json:"seat_num"`
	VehicleLicense    string `gorm:"type:varchar(100);comment:行驶证编码" json:"vehicle_license"`
	VehicleImg        string `gorm:"type:varchar(255);comment:行驶证照片Url" json:"vehicle_img"`
	CarImg            string `gorm:"type:varchar(255);comment:车辆外观照片" json:"car_img"`
	Status            int    `gorm:"type:int;comment:审核状态 1-待审核 2-审核通过 3-审核驳回 4-禁用"`
	InspectionExpireAt  string `gorm:"type:date;comment:车辆年检到期日" json:"inspection_expire_at"`
	InsuranceExpireAt   string `gorm:"type:date;comment:保险到期日" json:"insurance_expire_at"`
	MaintenanceExpireAt string `gorm:"type:date;comment:车辆保养/维修到期日" json:"maintenance_expire_at"`
}
