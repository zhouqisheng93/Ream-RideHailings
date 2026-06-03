package dao

import (
	"taxi25k/common/models"
	pbu "taxi25k/common/proto/user"

	"gorm.io/gorm"
)

// UserDAO 提供用户数据访问操作
type UserDAO struct {
	db *gorm.DB
}

// NewUserDAO 创建新的 UserDAO 实例
func NewUserDAO(db *gorm.DB) *UserDAO {
	return &UserDAO{db: db}
}

// IsPhoneExists 检查手机号是否已注册
func (dao *UserDAO) IsPhoneExists(phone string) (bool, error) {
	var count int64
	err := dao.db.Model(&models.User{}).Where("phone = ?", phone).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreateUser 创建用户
func (dao *UserDAO) CreateUser(user *models.User) error {
	return dao.db.Create(user).Error
}

// FindUserByPhone 根据手机号查找用户
func (dao *UserDAO) FindUserByPhone(phone string) (*models.User, error) {
	var user models.User
	err := dao.db.Where("phone = ?", phone).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindUserByID 根据ID查找用户
func (dao *UserDAO) FindUserByID(id int64) (*models.User, error) {
	var user models.User
	err := dao.db.Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新用户信息
func (dao *UserDAO) UpdateUser(user *models.User) error {
	return dao.db.Updates(user).Error
}

// SearchUsers 搜索用户（可根据条件扩展）
func (dao *UserDAO) SearchUsers(req *pbu.UserSearchReq) ([]models.User, error) {
	var list []models.User
	// 这里可以根据 req 中的条件构建查询，目前先返回所有用户
	err := dao.db.Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}
