package models

import (
	"gorm.io/gorm"
	pbu "taxi25k/common/proto/user"
)

type User struct {
	gorm.Model
	Phone    string `gorm:"type:varchar(50);comment:手机号"`
	Password string `gorm:"type:varchar(50);comment:密码"`
	NickName string `gorm:"type:varchar(50);comment:昵称" json:"nick_name"`
	Avatar   string `gorm:"type:varchar(255);comment:头像" json:"avatar"`
	IdCard   string `gorm:"type:varchar(50);comment:身份证号" json:"id_card"`
	IsName   string `gorm:"type:varchar(50);comment:真实姓名" json:"is_name"`
	Status   int    `gorm:"type:int;comment:状态 1 禁用 2 正常" `
	Role     int    `gorm:"type:int;default:1;comment:角色 1-乘客 2-司机 3-管理员"`
}

func (u *User) Creatadd(db *gorm.DB) error {
	return db.Debug().Create(&u).Error
}

func (u *User) Search(db *gorm.DB, r *pbu.UserSearchReq) []User {
	var list []User
	db.Debug().Model(&User{}).Find(&list)
	return list
}

func (u *User) FIndphone(db *gorm.DB, phone string) error {
	return db.Debug().Where("phone=?", phone).Find(&u).Error
}

func (u *User) FIndid(db *gorm.DB, id int64) error {
	return db.Debug().Where("id=?", id).Find(&u).Error
}

func (u *User) Updates(db *gorm.DB) error {
	return db.Debug().Updates(u).Error
}
