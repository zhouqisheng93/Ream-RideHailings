package models

import (
	"errors"
	"gorm.io/gorm"
	"taxi25k/common/pkg"
	pbd "taxi25k/common/proto/driver"
)

var (
	ErrDriverNotFound = errors.New("司机不存在")
)

// 司机表
type Driver struct {
	gorm.Model
	UserId        int     `gorm:"type:int;comment:用户Id" json:"user_id"`
	Name          string  `gorm:"type:varchar(30);comment:司机真实姓名" json:"name"`
	Phone         string  `gorm:"type:varchar(11) ;comment:手机号" json:"phone"`
	IdCard        string  `gorm:"type:varchar(18);comment:身份证" json:"id_card"`
	DriverLicense string  `gorm:"type:varchar(20);comment:驾驶证号" json:"driver_license"`
	CarId         int     `gorm:"type:int;comment:车辆Id" json:"car_id"`
	CarNo         string  `gorm:"type:varchar(15);comment:车牌号" json:"car_no"`
	CarType       int     `gorm:"type:int;comment:车辆类型 1-快车 -2专车 3-出租车" json:"car_type"`
	Score         float64 `gorm:"type:decimal(2,1);comment:司机评分 1-5分" json:"score"`
	Status        int     `gorm:"type:int;comment:状态 1-待审核 2-正常 3-封禁 4-离职" json:"status"`
	OnlineStatus  int     `gorm:"type:int;comment:在线状态 1-离线 2-在线 3-接单中" json:"online_status"`
	CurrentLng    float64 `gorm:"type:decimal(10,6);comment:当前经度" json:"current_lng"`
	CurrentLat    float64 `gorm:"type:decimal(10,6);comment:当前纬度" json:"current_lat"`
	RejectReason  string  `gorm:"type:varchar(500);comment:合规审核驳回原因" json:"reject_reason"`
}

func (d *Driver) FindById(db *gorm.DB, id int32) error {
	return db.Where("id=?", id).Find(&d).Error
}

func (d *Driver) UpdatedData(db *gorm.DB) error {
	return db.Updates(&d).Error
}

func (d *Driver) FindByList(db *gorm.DB, req *pbd.DriverListRequest) ([]Driver, int64) {
	var list []Driver
	var total int64
	tx := db.Model(&Driver{})
	if req.Name != "" {
		tx = tx.Where("name like ?", "%"+req.Name+"%")
	}
	if req.Status != 0 {
		tx = tx.Where("status=?", req.Status)
	}
	if req.Phone != "" {
		tx = tx.Where("phone=?", req.Phone)
	}
	tx.Count(&total).Scopes(pkg.Paginate(int(req.Page), int(req.PageSize))).Find(&list)
	return list, total
}

func (d *Driver) FindDriverByID(db *gorm.DB, id int64) error {
	return db.Debug().Where("id = ?", id).Find(d).Error
}

func (d *Driver) UpdateDriverStatus(tx *gorm.DB) error {
	return tx.Updates(d).Error
}
