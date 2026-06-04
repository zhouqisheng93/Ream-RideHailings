package models

import (
	couponPb "taxi25k/common/proto/coupon"
	"taxi25k/common/response"
	"time"

	"gorm.io/gorm"
)

type CouponRecord struct {
	gorm.Model
	UserID         int        `gorm:"type:bigint unsigned;not null;comment:用户关联ID" json:"user_id"`
	TimeLocationID int        `gorm:"type:bigint unsigned;not null;comment:优惠券联ID" json:"time_location_id"`
	Status         int        `gorm:"type:tinyint(1);default:1;not null;comment:状态: 1=未使用, 2=已使用, 3=已过期, 6=已锁定(下单时)" json:"status"`
	ObtainTime     time.Time  `gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:领取/发放时间" json:"obtain_time"`
	UsedTime       *time.Time `gorm:"type:datetime;comment:使用时间" json:"used_time"`
	OrderID        int        `gorm:"type:bigint unsigned;comment:订单关联ID" json:"order_id"`
	ExpireTime     time.Time  `gorm:"type:datetime;not null;comment:过期时间 (冗余字段，用于快速筛选过期券)" json:"expire_time"`
	SourceType     int        `gorm:"type:tinyint(1);not null;comment:来源: 1=注册赠送, 2=活动领取, 3=管理员发放, 4=推荐奖励" json:"source_type"`
}

func (c *CouponRecord) TableName() string {
	return "coupon_record"
}

func (c *CouponRecord) FindCouponRecord(db *gorm.DB, in *couponPb.CouponDisplayReq) []response.CouponDisplay {
	/*
		SELECT
		  coupon_record.obtain_time AS ObtainTime,
		  coupon_record.expire_time AS ExpireTime,
		  coupon_record.source_type AS SourceType,
		  time_locations.`name` AS Name,
		  time_locations.`value` AS Value,
		  time_locations.min_amount AS MinAmount,
		time_locations.time_location_rule AS TimeLocationRule
		FROM
		  users
		  LEFT JOIN coupon_record ON users.id = coupon_record.user_id
		  LEFT JOIN time_locations ON time_locations.id=coupon_record.time_location_id
	*/

	var data []response.CouponDisplay
	tx := db.Model(&User{}).Select("coupon_record.obtain_time AS ObtainTime",
		"coupon_record.expire_time AS ExpireTime",
		"coupon_record.source_type AS SourceType",
		"time_locations.`name` AS Name",
		"time_locations.`value` AS Value",
		"time_locations.min_amount AS MinAmount",
		"time_locations.time_location_rule AS TimeLocationRule",
	).Joins("LEFT JOIN coupon_record ON users.id = coupon_record.user_id").
		Joins("LEFT JOIN time_locations ON time_locations.id=coupon_record.time_location_id").
		Where("users.id=?", in.UserId)

	if in.Name != "" {
		tx = tx.Where("time_locations.name like ?", "%"+in.Name+"%")
	}
	if in.SourceType != 0 {
		tx = tx.Where("coupon_record.source_type=?", in.SourceType)
	}

	tx = tx.Find(&data)

	return data
}

func (c *CouponRecord) CouponRecordFind(db *gorm.DB, id int64) error {
	return db.Where("user_id=? && status=1", id).Find(c).Error
}

func (c *CouponRecord) UpdateStatus(db *gorm.DB) error {
	return db.Updates(c).Error
}

func (c *CouponRecord) FirstCouponRecord(db *gorm.DB, uid int, tid int) error {
	return db.Where("user_id=? AND time_location_id=?", uid, tid).First(c).Error
}

func (c *CouponRecord) AddCouponRecord(tx *gorm.DB) error {
	return tx.Create(c).Error
}
