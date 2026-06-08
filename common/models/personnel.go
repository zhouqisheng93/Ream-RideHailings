package models

import (
	"gorm.io/gorm"
)

// Personnel 统一人员基础表（所有角色共用：司机/调度/验票/乘客）
type Personnel struct {
	gorm.Model
	UserNo   string `gorm:"column:user_no;type:varchar(32);unique;not null;comment:人员编号"`
	Name     string `gorm:"column:name;type:varchar(32);not null;comment:姓名"`
	Phone    string `gorm:"column:phone;type:varchar(11);unique;not null;index;comment:手机号"`
	IDCard   string `gorm:"column:id_card;type:varchar(18);unique;not null;comment:身份证号"`
	Password string `gorm:"column:password;type:varchar(64);comment:登录密码(员工/调度使用)"`
	Email    string `gorm:"column:email;type:varchar(64);comment:邮箱"`
	Status   int8   `gorm:"column:status;type:tinyint;default:1;not null;comment:账号状态 1正常 0禁用"`
	ParentID *uint  `gorm:"column:parent_id;type:int unsigned;index;comment:上级人员ID"`

	// 关联关系
<<<<<<< HEAD
	Parent       *Personnel   `gorm:"foreignKey:ParentID"`   // 自引用上级
	Children     []Personnel  `gorm:"foreignKey:ParentID"`   // 自引用下级
	DriverDetail *DriverExt   `gorm:"foreignKey:PersonnelID"` // 一对一司机扩展信息
	UserRoles    []UserRole   `gorm:"foreignKey:PersonnelID"` // 一人多角色
	ImportLogs   []ImportLog  `gorm:"foreignKey:OperatorID"`  // 导入日志
}

// Role 角色表（系统固定5大角色）
type Role struct {
	gorm.Model
	RoleCode string `gorm:"column:role_code;type:varchar(32);unique;not null;comment:角色编码"`
	RoleName string `gorm:"column:role_name;type:varchar(32);not null;comment:角色名称"`
	RoleType int32  `gorm:"column:role_type;type:int;unique;not null;comment:角色类型 1企业员工 2司机 3调度员 4验票员 5乘客"`
=======
	DriverDetail *DriverDetail `gorm:"foreignKey:PersonnelID"` // 一对一司机扩展信息
	PassengerExt *PassengerExt `gorm:"foreignKey:PersonnelID"` // 一对一乘客扩展信息
	UserRoles    []UserRole    `gorm:"foreignKey:PersonnelID"` // 一人多角色
	ImportLogs   []ImportLog   `gorm:"foreignKey:OperatorID"`  // 导入日志
>>>>>>> dev_yao
}

// UserRole 用户角色关联表（实现一人多角色）
type UserRole struct {
	gorm.Model
<<<<<<< HEAD
<<<<<<< HEAD
	PersonnelID uint `gorm:"column:personnel_id;type:int unsigned;not null;index;comment:人员ID"`
	RoleID      uint `gorm:"column:role_id;type:int unsigned;not null;comment:角色ID"`
=======
	PersonnelID uint  `gorm:"column:personnel_id;type:bigint unsigned;not null;index;comment:人员ID"`
	RoleID      uint  `gorm:"column:role_id;type:bigint unsigned;not null;comment:角色ID"`
>>>>>>> dev_yxy
	RoleType    int32 `gorm:"column:role_type;type:int;not null;comment:角色类型"`
=======
	PersonnelID uint   `gorm:"column:personnel_id;type:bigint unsigned;not null;index;comment:人员ID"`
	RoleID      uint   `gorm:"column:role_id;type:bigint unsigned;not null;comment:角色ID"`
	RoleType    int32  `gorm:"column:role_type;type:int;not null;comment:角色类型"`
>>>>>>> dev_yao
}

// DriverDetail 司机详情扩展表（对应 driver_details）
type DriverDetail struct {
	gorm.Model
<<<<<<< HEAD
<<<<<<< HEAD
	PersonnelID   uint    `gorm:"column:personnel_id;type:int unsigned;unique;not null;comment:人员ID"`
=======
	PersonnelID   uint    `gorm:"column:personnel_id;type:bigint unsigned;unique;not null;index;comment:人员ID"`
>>>>>>> dev_yxy
=======
	PersonnelID   uint    `gorm:"column:personnel_id;type:bigint unsigned;unique;not null;index;comment:人员ID"`
>>>>>>> dev_yao
	DriverType    int32   `gorm:"column:driver_type;type:int;default:0;comment:司机类型 1班车 2接送 3顺风车"`
	OnlineStatus  int32   `gorm:"column:online_status;type:int;default:0;comment:在线状态 0离线 1在线 2接单中"`
	Score         float64 `gorm:"column:score;type:decimal(2,1);default:5.0;comment:服务评分 0.0~5.0"`
	DriverLicense string  `gorm:"column:driver_license;type:varchar(20);comment:驾驶证号"`
<<<<<<< HEAD
<<<<<<< HEAD
	VehicleID     uint    `gorm:"column:vehicle_id;type:int unsigned;comment:车辆ID"`
=======
	VehicleID     uint    `gorm:"column:vehicle_id;type:bigint unsigned;comment:车辆ID"`
>>>>>>> dev_yxy
=======
	AuditStatus   int32   `gorm:"column:audit_status;type:int;default:1;comment:审核状态 1待审核 2通过 3驳回"`
	RejectReason  string  `gorm:"column:reject_reason;type:varchar(500);comment:驳回原因"`
	VehicleID     uint    `gorm:"column:vehicle_id;type:bigint unsigned;comment:车辆ID"`
>>>>>>> dev_yao

	// 关联
	Vehicle *Vehicle `gorm:"foreignKey:VehicleID"`
}

func (DriverDetail) TableName() string {
	return "driver_details"
}

// Vehicle 车辆信息表
type Vehicle struct {
	gorm.Model
	CarNo    string `gorm:"column:car_no;type:varchar(15);unique;not null;comment:车牌号"`
	CarModel string `gorm:"column:car_model;type:varchar(32);comment:车型"`
	Color    string `gorm:"column:color;type:varchar(16);comment:颜色"`
}

// ImportLog 数据导入日志表
type ImportLog struct {
	gorm.Model
<<<<<<< HEAD
<<<<<<< HEAD
	OperatorID   uint   `gorm:"column:operator_id;type:int unsigned;not null;comment:操作人ID"`
=======
	OperatorID   uint   `gorm:"column:operator_id;type:bigint unsigned;not null;comment:操作人ID"`
>>>>>>> dev_yxy
=======
	OperatorID   uint   `gorm:"column:operator_id;type:bigint unsigned;not null;comment:操作人ID"`
>>>>>>> dev_yao
	FileName     string `gorm:"column:file_name;type:varchar(128);comment:文件名"`
	FileType     string `gorm:"column:file_type;type:varchar(16);comment:文件类型"`
	TotalCount   int64  `gorm:"column:total_count;type:bigint;comment:总条数"`
	SuccessCount int64  `gorm:"column:success_count;type:bigint;comment:成功条数"`
	FailCount    int64  `gorm:"column:fail_count;type:bigint;comment:失败条数"`
	ErrorDetail  string `gorm:"column:error_detail;type:text;comment:错误详情JSON"`
}

// Permission 接口权限配置表
type Permission struct {
	gorm.Model
	MethodName string `gorm:"column:method_name;type:varchar(128);not null;comment:gRPC方法全名"`
	RoleType   int32  `gorm:"column:role_type;type:int;not null;comment:允许访问的角色类型"`
}

// CommonAddress 常用地址表
type CommonAddress struct {
	gorm.Model
	PersonnelID uint    `gorm:"column:personnel_id;type:bigint unsigned;not null;index;comment:人员ID"`
	Label       string  `gorm:"column:label;type:varchar(32);not null;comment:标签(家/公司/其他)"`
	Address     string  `gorm:"column:address;type:varchar(256);not null;comment:详细地址"`
	Lat         float64 `gorm:"column:lat;type:decimal(10,6);comment:纬度"`
	Lng         float64 `gorm:"column:lng;type:decimal(10,6);comment:经度"`
}

// PassengerExt 乘客扩展信息表
type PassengerExt struct {
	gorm.Model
	PersonnelID       uint   `gorm:"column:personnel_id;type:bigint unsigned;unique;not null;index;comment:人员ID"`
	PaymentPreference string `gorm:"column:payment_preference;type:varchar(32);comment:支付偏好(wechat/alipay/cash)"`

	// 关联
	CommonAddresses []CommonAddress `gorm:"foreignKey:PersonnelID"`
}
