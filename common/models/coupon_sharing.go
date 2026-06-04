package models

import "gorm.io/gorm"

type CouponSharing struct {
	gorm.Model
	UserId         int    `gorm:"type:int;not null;comment:用户ID" json:"user_id"`
	TimeLocationId int    `gorm:"type:int;not null;comment:优惠券ID" json:"time_location_id"`
	RecipientId    int    `gorm:"type:int;not null;comment:接收者ID" json:"recipient_id"`
	Remark         string `gorm:"type:varchar(255);not null;comment:备注" json:"remark"`
}

func (c *CouponSharing) TableName() string {
	return "coupon_sharing"
}

func (c *CouponSharing) AddCouponSharing(db *gorm.DB) error {
	return db.Create(c).Error
}
