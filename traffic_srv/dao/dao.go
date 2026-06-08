// Package dao 动态路线/交通提醒数据访问层
// 提供交通通知记录与路线数据的增删改查，基于 GORM 操作 MySQL
package dao

import (
	"gorm.io/gorm"

	"taxi25k/common/models"
)

// TrafficDAO 交通数据访问层
type TrafficDAO struct {
	db *gorm.DB
}

// NewTrafficDAO 创建交通数据访问实例
func NewTrafficDAO(db *gorm.DB) *TrafficDAO {
	return &TrafficDAO{db: db}
}

// ==================== 交通通知 ====================

// InsertNotification 插入一条交通通知记录
func (dao *TrafficDAO) InsertNotification(n *models.TrafficNotification) error {
	return dao.db.Create(n).Error
}

// BatchInsertNotifications 批量插入交通通知
func (dao *TrafficDAO) BatchInsertNotifications(list []models.TrafficNotification) error {
	if len(list) == 0 {
		return nil
	}
	return dao.db.CreateInBatches(list, 50).Error
}

// GetNotificationsByOrder 根据订单ID查询最近通知（默认最多返回20条）
func (dao *TrafficDAO) GetNotificationsByOrder(orderId int64, limit int) ([]models.TrafficNotification, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	var list []models.TrafficNotification
	err := dao.db.Where("order_id = ?", orderId).
		Order("created_at DESC").
		Limit(limit).
		Find(&list).Error
	return list, err
}

// GetActiveNotifications 查询该订单下仍在有效期内的通知
func (dao *TrafficDAO) GetActiveNotifications(orderId int64) ([]models.TrafficNotification, error) {
	var list []models.TrafficNotification
	err := dao.db.Where("order_id = ? AND push_status = 1", orderId).
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}

// UpdateNotificationStatus 更新通知阅读/过期状态
func (dao *TrafficDAO) UpdateNotificationStatus(id uint, status int) error {
	return dao.db.Model(&models.TrafficNotification{}).
		Where("id = ?", id).
		Update("push_status", status).Error
}

// ==================== 路线管理 ====================

// InsertRoute 插入一条替代路线
func (dao *TrafficDAO) InsertRoute(r *models.TrafficRoute) error {
	return dao.db.Create(r).Error
}

// BatchInsertRoutes 批量插入路线
func (dao *TrafficDAO) BatchInsertRoutes(routes []models.TrafficRoute) error {
	if len(routes) == 0 {
		return nil
	}
	return dao.db.CreateInBatches(routes, 20).Error
}

// GetRoutesByOrder 根据订单ID查询所有路线
func (dao *TrafficDAO) GetRoutesByOrder(orderId int64) ([]models.TrafficRoute, error) {
	var list []models.TrafficRoute
	err := dao.db.Where("order_id = ?", orderId).
		Order("is_current DESC, duration_min ASC").
		Find(&list).Error
	return list, err
}

// SetCurrentRoute 将指定路线设为当前选中路线（先清除其他路线的is_current标志）
func (dao *TrafficDAO) SetCurrentRoute(orderId int64, routeId uint) error {
	return dao.db.Transaction(func(tx *gorm.DB) error {
		// 清除该订单所有路线的 is_current
		if err := tx.Model(&models.TrafficRoute{}).
			Where("order_id = ?", orderId).
			Update("is_current", false).Error; err != nil {
			return err
		}
		// 设置指定路线为当前
		return tx.Model(&models.TrafficRoute{}).
			Where("id = ? AND order_id = ?", routeId, orderId).
			Update("is_current", true).Error
	})
}

// LockRoute 锁定指定路线（锁定后不再推送切换建议）
func (dao *TrafficDAO) LockRoute(orderId int64, routeId uint) error {
	return dao.db.Transaction(func(tx *gorm.DB) error {
		// 清除所有锁
		if err := tx.Model(&models.TrafficRoute{}).
			Where("order_id = ?", orderId).
			Update("is_locked", false).Error; err != nil {
			return err
		}
		// 锁定并设为当前
		return tx.Model(&models.TrafficRoute{}).
			Where("id = ? AND order_id = ?", routeId, orderId).
			Updates(map[string]interface{}{
				"is_current": true,
				"is_locked":  true,
			}).Error
	})
}

// IsRouteLocked 检查某订单是否有路线被锁定
func (dao *TrafficDAO) IsRouteLocked(orderId int64) (bool, error) {
	var count int64
	err := dao.db.Model(&models.TrafficRoute{}).
		Where("order_id = ? AND is_locked = 1", orderId).
		Count(&count).Error
	return count > 0, err
}

// DeleteRoutesByOrder 删除某订单下所有路线（用于路线刷新前清理旧数据）
func (dao *TrafficDAO) DeleteRoutesByOrder(orderId int64) error {
	return dao.db.Where("order_id = ?", orderId).Delete(&models.TrafficRoute{}).Error
}

// GetRouteById 按主键ID查询路线
func (dao *TrafficDAO) GetRouteById(id uint) (*models.TrafficRoute, error) {
	var route models.TrafficRoute
	err := dao.db.First(&route, id).Error
	if err != nil {
		return nil, err
	}
	return &route, nil
}
