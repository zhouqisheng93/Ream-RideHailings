package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Phone    string `gorm:"type:varchar(50);comment:手机号"`
	Password string `gorm:"type:varchar(50);comment:密码"`
	NickName string `gorm:"type:varchar(50);comment:昵称"`
	Avatar   string `gorm:"type:varchar(255);comment:头像"`
	GenDer   string `gorm:"type:enum('男','女');comment:性别"`
	IdCard   string `gorm:"type:varchar(50);comment:身份证号"`
	IsName   string `gorm:"type:varchar(50);comment:真实姓名"`
	Status   int    `gorm:"type:int;comment:状态 1 禁用 2 正常"`
}
