package dao

import (
	"taxi25k/common/models"

	"gorm.io/gorm"
)

type CouponDAO struct {
	db *gorm.DB
}

func NewCouponDAO(db *gorm.DB) *CouponDAO {
	return &CouponDAO{db: db}
}

func (d *CouponDAO) AddCoupon(location *models.TimeLocation) error {
	return d.db.Create(location).Error
}

func (d *CouponDAO) FirstUser(id int64) error {
	var user models.User
	return d.db.Model(&models.User{}).Where("id=?", id).First(&user).Error
}

func (d *CouponDAO) FirstTimeLocations(id int64) error {
	var timeLocationModel models.TimeLocation
	return d.db.Model(&models.TimeLocation{}).Where("time_locations.id=?", id).First(&timeLocationModel).Error
}

func (d *CouponDAO) AddCouponRecord(m *models.CouponRecord) error {
	return d.db.Create(m).Error
}

func (d *CouponDAO) GetCouponRecordByID(id int64) (*models.CouponRecord, error) {
	var record models.CouponRecord
	err := d.db.Where("id = ?", id).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (d *CouponDAO) GetCouponRecordByUserAndID(userID, recordID int64) (*models.CouponRecord, error) {
	var record models.CouponRecord
	err := d.db.Where("user_id = ? AND id = ?", userID, recordID).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (d *CouponDAO) GetTimeLocationByID(id int64) (*models.TimeLocation, error) {
	var tl models.TimeLocation
	err := d.db.Where("id = ?", id).First(&tl).Error
	if err != nil {
		return nil, err
	}
	return &tl, nil
}
