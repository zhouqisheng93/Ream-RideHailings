package service

import (
	"taxi25k/common/models"
	"taxi25k/common/pkg/consts"

	"gorm.io/gorm"
)

// ===================== 策略模式：角色行为解耦 =====================

// RoleBehavior 角色行为接口（策略接口）
type RoleBehavior interface {
	RoleType() int32
	Validate(p *models.Personnel) error
	AfterCreate(db *gorm.DB, p *models.Personnel, extra map[string]interface{}) error
}

// ===================== 具体角色策略实现 =====================

// DriverBehavior 司机角色行为
type DriverBehavior struct{}

func (b *DriverBehavior) RoleType() int32 { return consts.RoleDriver }
func (b *DriverBehavior) Validate(p *models.Personnel) error {
	return nil
}
func (b *DriverBehavior) AfterCreate(db *gorm.DB, p *models.Personnel, extra map[string]interface{}) error {
	driverType, _ := extra["driver_type"].(int32)
	driverLicense, _ := extra["driver_license"].(string)
	carNo, _ := extra["car_no"].(string)
	carModel, _ := extra["car_model"].(string)

	de := &models.DriverDetail{
		PersonnelID:   p.ID,
		DriverType:    driverType,
		DriverLicense: driverLicense,
		Score:         5.0,
	}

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
	return nil
}

// ===================== 策略工厂 =====================

var roleRegistry = initRoleRegistry()

func initRoleRegistry() map[int32]RoleBehavior {
	return map[int32]RoleBehavior{
		consts.RoleDriver:    &DriverBehavior{},
		consts.RolePassenger: &PassengerBehavior{},
	}
}

// GetRoleBehavior 根据角色类型获取对应策略
func GetRoleBehavior(roleType int32) (RoleBehavior, bool) {
	b, ok := roleRegistry[roleType]
	return b, ok
}
