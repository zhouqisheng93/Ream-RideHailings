package consts

// 用户角色定义
const (
	RoleAdmin = 1 // 管理员

	//RolePassenger = 1 // 乘客
	//RoleDriver = 2 // 司机
	
)

// RoleName 角色中文名映射
var RoleName = map[int]string{
	RolePassenger: "乘客",
	//RoleDriver:    "司机",
	RoleAdmin: "管理员",
}
