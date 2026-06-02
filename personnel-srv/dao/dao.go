package dao

import (
	"gorm.io/gorm"
	"taxi25k/common/models"
	"taxi25k/common/pkg"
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
	err := d.db.Where("id = ?", id).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetPersonnelByPhone 根据手机号查询人员
func (d *PersonnelDAO) GetPersonnelByPhone(phone string) (*models.Personnel, error) {
	var p models.Personnel
	err := d.db.Where("phone = ?", phone).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetPersonnelByIDCard 根据身份证查询人员
func (d *PersonnelDAO) GetPersonnelByIDCard(idCard string) (*models.Personnel, error) {
	var p models.Personnel
	err := d.db.Where("id_card = ?", idCard).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetPersonnelByUserNo 根据人员编号查询
func (d *PersonnelDAO) GetPersonnelByUserNo(userNo string) (*models.Personnel, error) {
	var p models.Personnel
	err := d.db.Where("user_no = ?", userNo).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// dao/personnel.go
// GetDriverDetailsByPersonnelIDs 批量根据人员id查询司机扩展信息
func (d *PersonnelDAO) GetDriverDetailsByPersonnelIDs(personnelIDs []uint) (map[uint]*models.Driver, error) {
	var details []models.Driver
	err := d.db.Model(&models.Driver{}).
		Where("personnel_id IN ?", personnelIDs).
		Find(&details).Error
	if err != nil {
		return nil, err
	}
	// 组装map key:personnel_id
	detailMap := make(map[uint]*models.Driver, len(details))
	for _, item := range details {
		temp := item // 拷贝，避免循环变量覆盖
		detailMap[uint(item.UserId)] = &temp
	}
	return detailMap, nil
}

// ListDrivers 司机列表查询
func (d *PersonnelDAO) ListDrivers(keyword string, driverType, onlineStatus int32, page, pageSize int) ([]models.Personnel, int64, error) {
	var list []models.Personnel
	var total int64

	// 子查询：先找到有司机角色的personnel_id
	var driverRolePersonnelIDs []uint
	d.db.Model(&models.UserRole{}).Where("role_type = ?", 2).Pluck("personnel_id", &driverRolePersonnelIDs)

	query := d.db.Model(&models.Personnel{}).Where("id IN ?", driverRolePersonnelIDs)

	if keyword != "" {
		query = query.Where("name LIKE ? OR phone LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	// 如果有过滤条件，需要join driver_details表
	if driverType > 0 || onlineStatus >= 0 {
		query = query.Joins("JOIN driver_details ON driver_details.personnel_id = personnel.id")
		if driverType > 0 {
			query = query.Where("driver_details.driver_type = ?", driverType)
		}
		if onlineStatus >= 0 {
			query = query.Where("driver_details.online_status = ?", onlineStatus)
		}
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("personnel.created_at DESC").
		Scopes(pkg.Paginate(page, pageSize)).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// GetRoleTypesByPersonnelID 获取人员的角色类型列表
func (d *PersonnelDAO) GetRoleTypesByPersonnelID(personnelID uint) ([]int32, error) {
	var roleTypes []int32
	err := d.db.Model(&models.UserRole{}).
		Where("personnel_id = ?", personnelID).
		Pluck("role_type", &roleTypes).Error //Pluck：GORM 专用函数，只查询指定一列，直接映射到切片，不用定义完整结构体，性能更高
	return roleTypes, err
}

// GetDriverExtByPersonnelID 根据人员ID查询司机扩展信息
func (d *PersonnelDAO) GetDriverExtByPersonnelID(personnelID uint) (*models.DriverExt, error) {
	var de models.DriverExt
	// 根据人员ID，从user_role角色关联表取出所有role_type
	err := d.db.
		Where("personnel_id = ?", personnelID).
		Preload("Vehicle"). //Preload 是 GORM 预加载，执行一条 SQL JOIN 两张表，一次性把司机信息 + 车辆信息查出来
		First(&de).Error
	if err != nil {
		return nil, err
	}
	return &de, nil
}

// BatchUpdateDriverOnlineStatus 批量更新司机在线状态
func (d *PersonnelDAO) BatchUpdateDriverOnlineStatus(personnelIDs []int64, status int32) (int64, error) {
	result := d.db.Model(&models.DriverExt{}).
		Where("personnel_id IN ?", personnelIDs).
		Update("online_status", status)
	return result.RowsAffected, result.Error
}
