// Package dao 避雨上车点导航数据访问层
// 提供推荐上车点记录的增删改查，基于 GORM 操作 MySQL
package dao

import (
	"gorm.io/gorm"

	"taxi25k/common/models"
)

// RainShelterDAO 避雨上车点数据访问层
type RainShelterDAO struct {
	db *gorm.DB
}

// NewRainShelterDAO 创建数据访问实例
func NewRainShelterDAO(db *gorm.DB) *RainShelterDAO {
	return &RainShelterDAO{db: db}
}

// InsertPickupPoint 插入一条避雨上车点推荐记录
func (dao *RainShelterDAO) InsertPickupPoint(p *models.RainShelterPickupPoint) error {
	return dao.db.Create(p).Error
}

// BatchInsertPickupPoints 批量插入上车点记录
func (dao *RainShelterDAO) BatchInsertPickupPoints(list []models.RainShelterPickupPoint) error {
	if len(list) == 0 {
		return nil
	}
	return dao.db.CreateInBatches(list, 20).Error
}

// GetPickupHistory 根据用户ID查询最近的上车点推荐历史
func (dao *RainShelterDAO) GetPickupHistory(userId int64, limit int) ([]models.RainShelterPickupPoint, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	var list []models.RainShelterPickupPoint
	err := dao.db.Where("user_id = ?", userId).
		Order("created_at DESC").
		Limit(limit).
		Find(&list).Error
	return list, err
}

// GetPickupHistoryByCity 根据用户和城市查询推荐历史
func (dao *RainShelterDAO) GetPickupHistoryByCity(userId int64, city string, limit int) ([]models.RainShelterPickupPoint, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	var list []models.RainShelterPickupPoint
	err := dao.db.Where("user_id = ? AND city = ?", userId, city).
		Order("created_at DESC").
		Limit(limit).
		Find(&list).Error
	return list, err
}
