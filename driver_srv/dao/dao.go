package dao

import (
	"gorm.io/gorm"
	"taxi25k/common/models"
	"taxi25k/common/pkg"
	pbd "taxi25k/common/proto/driver"
)

// DriverDAO 提供司机数据访问操作
type DriverDAO struct {
	db *gorm.DB
}

// NewDriverDAO 创建新的 DriverDAO 实例
func NewDriverDAO(db *gorm.DB) *DriverDAO {
	return &DriverDAO{db: db}
}

// IsPhoneExists 检查手机号是否已注册
func (dao *DriverDAO) IsPhoneExists(phone string) (bool, error) {
	var count int64
	err := dao.db.Model(&models.Driver{}).Where("phone = ?", phone).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// IsIdCardExists 检查身份证是否已注册
func (dao *DriverDAO) IsIdCardExists(idCard string) (bool, error) {
	var count int64
	err := dao.db.Model(&models.Driver{}).Where("id_card = ?", idCard).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreateDriver 创建司机记录
func (dao *DriverDAO) CreateDriver(driver *models.Driver) error {
	return dao.db.Create(driver).Error
}

// FindDriverByID 根据ID查找司机
func (dao *DriverDAO) FindDriverByID(id int32) (*models.Driver, error) {
	var driver models.Driver
	err := dao.db.Where("id = ?", id).First(&driver).Error
	if err != nil {
		return nil, err
	}
	return &driver, nil
}

// UpdateDriver 更新司机数据
func (dao *DriverDAO) UpdateDriver(driver *models.Driver) error {
	return dao.db.Updates(driver).Error
}

// UpdateDriverLocation 更新司机位置
func (dao *DriverDAO) UpdateDriverLocation(driverID int32, lat, lng float64) error {
	return dao.db.Model(&models.Driver{}).
		Where("id = ?", driverID).
		Updates(map[string]interface{}{
			"current_lat": lat,
			"current_lng": lng,
		}).Error
}

// FindDriverList 获取司机列表（分页、过滤）
func (dao *DriverDAO) FindDriverList(req *pbd.DriverListRequest) ([]models.Driver, int64, error) {
	var list []models.Driver
	var total int64
	tx := dao.db.Model(&models.Driver{})
	if req.Name != "" {
		tx = tx.Where("name LIKE ?", "%"+req.Name+"%")
	}
	if req.Status != 0 {
		tx = tx.Where("status = ?", req.Status)
	}
	if req.Phone != "" {
		tx = tx.Where("phone = ?", req.Phone)
	}
	err := tx.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}
	err = tx.Scopes(pkg.Paginate(int(req.Page), int(req.PageSize))).Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// 使用示例：
// import "taxi25k/driver_srv/dao"
// import "taxi25k/common/config"
//
// func example() {
//     driverDAO := dao.NewDriverDAO(config.DB)
//     // 检查手机号是否存在
//     exists, err := driverDAO.IsPhoneExists("13800138000")
//     // 创建司机
//     driver := &models.Driver{...}
//     err = driverDAO.CreateDriver(driver)
//     // 查询司机列表
//     req := &pbd.DriverListRequest{Page: 1, PageSize: 10}
//     list, total, err := driverDAO.FindDriverList(req)
// }
