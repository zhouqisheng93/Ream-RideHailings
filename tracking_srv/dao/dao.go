package dao

import (
	"gorm.io/gorm"
	"taxi25k/common/models"
)

// TrackingDAO 位置追踪数据访问层
type TrackingDAO struct {
	db *gorm.DB
}

func NewTrackingDAO(db *gorm.DB) *TrackingDAO {
	return &TrackingDAO{db: db}
}

// InsertRecord 写入一条轨迹记录（冷数据）
func (dao *TrackingDAO) InsertRecord(r *models.TrackingRecord) error {
	return dao.db.Create(r).Error
}

// BatchInsert 批量写入轨迹记录（定时刷盘）
func (dao *TrackingDAO) BatchInsert(records []models.TrackingRecord) error {
	if len(records) == 0 {
		return nil
	}
	return dao.db.CreateInBatches(records, 100).Error
}

// GetTrackByDriver 分页查询司机轨迹
func (dao *TrackingDAO) GetTrackByDriver(driverID int, startTime, endTime int64, page, pageSize int32) ([]models.TrackingRecord, int64, error) {
	list := make([]models.TrackingRecord, 0, pageSize)
	var total int64

	tx := dao.db.Model(&models.TrackingRecord{}).
		Where("driver_id = ?", driverID)

	if startTime > 0 {
		tx = tx.Where("report_time >= ?", startTime)
	}
	if endTime > 0 {
		tx = tx.Where("report_time <= ?", endTime)
	}

	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := tx.Order("report_time ASC").
		Offset(int(offset)).
		Limit(int(pageSize)).
		Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// DeleteOldRecords 清理过期冷数据（保留N天）
func (dao *TrackingDAO) DeleteOldRecords(beforeTime int64) (int64, error) {
	result := dao.db.Where("report_time < ?", beforeTime).Delete(&models.TrackingRecord{})
	return result.RowsAffected, result.Error
}
