package models

import "gorm.io/gorm"

const (
	CollectionCollected   = 1 // 已收藏
	CollectionUncollected = 2 // 取消收藏
)

type CouponCollection struct {
	gorm.Model
	UserID         int `gorm:"type:bigint unsigned;not null;comment:用户关联ID" json:"user_id"`
	TimeLocationID int `gorm:"type:bigint unsigned;not null;comment:优惠券ID" json:"time_location_id"`
	CollectionType int `gorm:"type:tinyint(1);not null;comment:收藏状态: 1=已收藏, 2=取消收藏" json:"collection_type"`
}

func (c *CouponCollection) TableName() string {
	return "coupon_collection"
}

func (c *CouponCollection) FirstCouponCollection(db *gorm.DB, uid int, tid int) error {
	return db.Where("user_id=? AND time_location_id=?", uid, tid).First(c).Error
}

func (c *CouponCollection) UpdateCollectionType(db *gorm.DB) error {
	return db.Model(&CouponCollection{}).Where("user_id=? AND time_location_id=?", c.UserID, c.TimeLocationID).
		Updates(map[string]interface{}{
			"collection_type": c.CollectionType,
		}).Error

}

func (c *CouponCollection) AddCouponCollection(db *gorm.DB) error {
	return db.Create(c).Error
}
