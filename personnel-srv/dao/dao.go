package dao

import (
	"errors"
	"gorm.io/gorm"
	"taxi25k/common/models"
	pbp "taxi25k/common/proto/personnel"
)

// PersonnelDAO 人员管理数据访问层
type PersonnelDAO struct {
	db *gorm.DB
}

// NewPersonnelDAO 创建 DAO 实例
func NewPersonnelDAO(db *gorm.DB) *PersonnelDAO {
	return &PersonnelDAO{db: db}
}

// ===================== Personnel 基础操作 =====================

// GetPersonnelByID 根据ID查询人员
func (d *PersonnelDAO) GetPersonnelByID(id int64) (*models.Personnel, error) {
	var p models.Personnel
	if err := d.db.Where("id = ?", id).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

// UpdatePersonnel 更新人员基础信息
func (d *PersonnelDAO) UpdatePersonnel(id int64, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	return d.db.Model(&models.Personnel{}).Where("id = ?", id).Updates(updates).Error
}

// ===================== 角色操作 =====================

// GetRoleTypesByPersonnelID 获取人员的角色类型列表
func (d *PersonnelDAO) GetRoleTypesByPersonnelID(personnelID uint) ([]int32, error) {
	var roleTypes []int32
	err := d.db.Model(&models.UserRole{}).
		Where("personnel_id = ?", personnelID).
		Pluck("role_type", &roleTypes).Error
	return roleTypes, err
}

// HasRole 检查人员是否拥有指定角色
func (d *PersonnelDAO) HasRole(personnelID uint, roleType int32) (bool, error) {
	var count int64
	err := d.db.Model(&models.UserRole{}).
		Where("personnel_id = ? AND role_type = ?", personnelID, roleType).
		Count(&count).Error

	return count > 0, err
}

// EnsureRole 确保人员拥有指定角色（幂等操作）
func (d *PersonnelDAO) EnsureRole(personnelID uint, roleType int32) error {
	has, err := d.HasRole(personnelID, roleType)
	if err != nil {
		return err
	}
	if has {
		return nil
	}
	return d.db.Create(&models.UserRole{
		PersonnelID: personnelID,
		RoleType:    roleType,
	}).Error
}

// ===================== 司机扩展信息 =====================

// GetDriverDetailByPersonnelID 根据人员ID查询司机扩展信息（含车辆）
func (d *PersonnelDAO) GetDriverDetailByPersonnelID(personnelID uint) (*models.DriverDetail, error) {
	var dd models.DriverDetail
	err := d.db.Where("personnel_id = ?", personnelID).
		Preload("Vehicle").
		First(&dd).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &dd, nil
}

// CreateDriverDetail 创建司机扩展信息
func (d *PersonnelDAO) CreateDriverDetail(dd *models.DriverDetail) error {
	return d.db.Create(dd).Error
}

// UpdateDriverDetail 更新司机扩展信息
func (d *PersonnelDAO) UpdateDriverDetail(personnelID uint, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	return d.db.Model(&models.DriverDetail{}).Where("personnel_id = ?", personnelID).Updates(updates).Error
}

// ===================== 乘客扩展信息 =====================

// GetPassengerExtByPersonnelID 根据人员ID查询乘客扩展信息（含常用地址）
func (d *PersonnelDAO) GetPassengerExtByPersonnelID(personnelID uint) (*models.PassengerExt, error) {
	var pe models.PassengerExt
	err := d.db.Where("personnel_id = ?", personnelID).
		Preload("CommonAddresses").
		First(&pe).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &pe, nil
}

// CreatePassengerExt 创建乘客扩展信息
func (d *PersonnelDAO) CreatePassengerExt(pe *models.PassengerExt) error {
	return d.db.Create(pe).Error
}

// UpdatePassengerExt 更新乘客扩展信息
func (d *PersonnelDAO) UpdatePassengerExt(personnelID uint, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	return d.db.Model(&models.PassengerExt{}).Where("personnel_id = ?", personnelID).Updates(updates).Error
}

// ReplaceCommonAddresses 替换常用地址（事务：先删后增，保证一致性）
func (d *PersonnelDAO) ReplaceCommonAddresses(personnelID uint, addrs []*pbp.CommonAddress) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("personnel_id = ?", personnelID).Delete(&models.CommonAddress{}).Error; err != nil {
			return err
		}
		for _, a := range addrs {
			addr := models.CommonAddress{
				PersonnelID: personnelID,
				Label:       a.Label,
				Address:     a.Address,
				Lat:         a.Lat,
				Lng:         a.Lng,
			}
			if err := tx.Create(&addr).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ===================== 车辆信息 =====================

// GetVehicleByCarNo 按车牌号查车辆
func (d *PersonnelDAO) GetVehicleByCarNo(carNo string) (*models.Vehicle, error) {
	var v models.Vehicle
	err := d.db.Where("car_no = ?", carNo).First(&v).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

// CreateVehicle 创建车辆信息
func (d *PersonnelDAO) CreateVehicle(v *models.Vehicle) error {
	return d.db.Create(v).Error
}

// FindOrCreateVehicle 查找或创建车辆（按车牌号，幂等操作）
func (d *PersonnelDAO) FindOrCreateVehicle(carNo, carModel string) (*models.Vehicle, error) {
	v, err := d.GetVehicleByCarNo(carNo)
	if err != nil {
		return nil, err
	}
	if v != nil {
		return v, nil
	}
	v = &models.Vehicle{
		CarNo:    carNo,
		CarModel: carModel,
	}
	if err := d.CreateVehicle(v); err != nil {
		return nil, err
	}
	return v, nil
}
