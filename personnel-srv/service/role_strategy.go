package service

import (
	"taxi25k/common/models"
	"taxi25k/common/pkg/consts"

	"gorm.io/gorm"
)

// ===================== 策略模式：角色行为解耦 =====================
// 每种角色实现 RoleBehavior 接口，避免 if-else 硬编码

// RoleBehavior 角色行为接口（策略接口）
// 每种角色有自己独特地校验、创建后续操作等行为
type RoleBehavior interface {
	// RoleType 返回角色类型
	RoleType() int32
	// Validate 角色特有校验（如司机必须有驾驶证）
	Validate(p *models.Personnel) error
	// AfterCreate 人员创建后的角色特有操作（如司机创建扩展信息）
	AfterCreate(db *gorm.DB, p *models.Personnel, extra map[string]interface{}) error
}

// ===================== 具体角色策略实现 =====================

// EmployeeBehavior 员工角色行为
type EmployeeBehavior struct{}

func (b *EmployeeBehavior) RoleType() int32 { return consts.RoleEmployee }
func (b *EmployeeBehavior) Validate(p *models.Personnel) error {
	if p.Phone == "" {
		return ErrPhoneRequired
	}
	return nil
}
func (b *EmployeeBehavior) AfterCreate(db *gorm.DB, p *models.Personnel, _ map[string]interface{}) error {
	return nil // 员工无额外操作
}

// DriverBehavior 司机角色行为
type DriverBehavior struct{}

func (b *DriverBehavior) RoleType() int32 { return consts.RoleDriver }
func (b *DriverBehavior) Validate(p *models.Personnel) error {
	return nil // 基础校验由上层完成
}
func (b *DriverBehavior) AfterCreate(db *gorm.DB, p *models.Personnel, extra map[string]interface{}) error {
	driverType, _ := extra["driver_type"].(int32)
	driverLicense, _ := extra["driver_license"].(string)
	carNo, _ := extra["car_no"].(string)
	carModel, _ := extra["car_model"].(string)

	de := &models.DriverExt{
		PersonnelID:   p.ID,
		DriverType:    driverType,
		DriverLicense: driverLicense,
		Score:         5.0,
	}

	// 关联车辆
	if carNo != "" {
		var v models.Vehicle
		err := db.Where("car_no = ?", carNo).First(&v).Error
		if err != nil {
			v = models.Vehicle{
				CarNo:    carNo,
				CarModel: carModel,
			}
			db.Create(&v)
		}
		de.VehicleID = v.ID
	}
	return db.Create(de).Error
}

// PassengerBehavior 乘客角色行为
type PassengerBehavior struct{}

func (b *PassengerBehavior) RoleType() int32 { return consts.RolePassenger }
func (b *PassengerBehavior) Validate(p *models.Personnel) error {
	return nil
}
func (b *PassengerBehavior) AfterCreate(db *gorm.DB, p *models.Personnel, _ map[string]interface{}) error {
	return nil // 乘客无额外操作
}

// DispatcherBehavior 调度员角色行为
type DispatcherBehavior struct{}

func (b *DispatcherBehavior) RoleType() int32 { return consts.RoleDispatcher }
func (b *DispatcherBehavior) Validate(p *models.Personnel) error {
	if p.Password == "" {
		return ErrPasswordRequired
	}
	return nil
}
func (b *DispatcherBehavior) AfterCreate(db *gorm.DB, p *models.Personnel, _ map[string]interface{}) error {
	return nil
}

// InspectorBehavior 验票员角色行为
type InspectorBehavior struct{}

func (b *InspectorBehavior) RoleType() int32 { return consts.RoleInspector }
func (b *InspectorBehavior) Validate(p *models.Personnel) error {
	return nil
}
func (b *InspectorBehavior) AfterCreate(db *gorm.DB, p *models.Personnel, _ map[string]interface{}) error {
	return nil
}

// ===================== 策略工厂 =====================

// roleRegistry 角色策略注册表（单例）
var roleRegistry = initRoleRegistry()

func initRoleRegistry() map[int32]RoleBehavior {
	return map[int32]RoleBehavior{
		consts.RoleEmployee:   &EmployeeBehavior{},
		consts.RoleDriver:     &DriverBehavior{},
		consts.RolePassenger:  &PassengerBehavior{},
		consts.RoleDispatcher: &DispatcherBehavior{},
		consts.RoleInspector:  &InspectorBehavior{},
	}
}

// GetRoleBehavior 根据角色类型获取对应策略
func GetRoleBehavior(roleType int32) (RoleBehavior, bool) {
	b, ok := roleRegistry[roleType]
	return b, ok
}

// ===================== 公共错误 =====================

var (
	ErrPhoneRequired    = constError("手机号不能为空")
	ErrPasswordRequired = constError("调度员必须设置密码")
)

type constError string

func (e constError) Error() string { return string(e) }
