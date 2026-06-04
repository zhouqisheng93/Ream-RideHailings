// Package dao 道路积水上报数据访问层
// 提供积水上报记录的增删改查，基于 GORM 操作 MySQL
package dao

import (
	"gorm.io/gorm"
	"taxi25k/common/models"
)

// FloodDAO 积水数据访问层
type FloodDAO struct {
	db *gorm.DB
}

// NewFloodDAO 创建积水数据访问实例
func NewFloodDAO(db *gorm.DB) *FloodDAO {
	return &FloodDAO{db: db}
}

// InsertReport 插入一条积水上报记录
// 参数：
//   - r: 积水上报记录（已填充风险等级等信息）
//
// 返回：
//   - error: 写入失败时返回错误信息
func (dao *FloodDAO) InsertReport(r *models.FloodReport) error {
	return dao.db.Create(r).Error
}

// GetReportById 根据ID查询单条积水上报记录
func (dao *FloodDAO) GetReportById(id uint) (*models.FloodReport, error) {
	var report models.FloodReport
	err := dao.db.First(&report, id).Error
	if err != nil {
		return nil, err
	}
	return &report, nil
}

// GetReportsByUser 分页查询指定用户的积水上报历史
// 参数：
//   - userId: 用户ID
//   - page: 页码（从1开始）
//   - pageSize: 每页条数
func (dao *FloodDAO) GetReportsByUser(userId int64, page, pageSize int) ([]models.FloodReport, int64, error) {
	var list []models.FloodReport
	var total int64

	tx := dao.db.Model(&models.FloodReport{}).Where("user_id = ?", userId)

	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := tx.Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// GetReportsByCity 按城市查询积水上报（供运营后台及预警分析使用）
// 参数：
//   - city: 城市名称
//   - riskLevel: 风险等级过滤（空字符串表示不过滤）
//   - status: 处置状态过滤（0表示不过滤）
//   - page, pageSize: 分页参数
func (dao *FloodDAO) GetReportsByCity(city string, riskLevel string, status int, page, pageSize int) ([]models.FloodReport, int64, error) {
	var list []models.FloodReport
	var total int64

	tx := dao.db.Model(&models.FloodReport{}).Where("city = ?", city)

	// 按风险等级过滤
	if riskLevel != "" {
		tx = tx.Where("risk_level = ?", riskLevel)
	}
	// 按处置状态过滤
	if status > 0 {
		tx = tx.Where("status = ?", status)
	}

	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := tx.Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// UpdateReportStatus 更新积水上报的处置状态
func (dao *FloodDAO) UpdateReportStatus(id uint, status int) error {
	return dao.db.Model(&models.FloodReport{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// CountHighRiskInCity 统计某城市当前高风险及以上的积水点数量（用于预警命中判断）
func (dao *FloodDAO) CountHighRiskInCity(city string) (int64, error) {
	var count int64
	err := dao.db.Model(&models.FloodReport{}).
		Where("city = ? AND risk_level IN (?, ?)", city, models.FloodRiskHigh, models.FloodRiskCritical).
		Count(&count).Error
	return count, err
}
