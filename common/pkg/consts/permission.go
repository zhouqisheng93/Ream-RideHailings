package consts

// 用户角色定义
const (
	RoleAdmin = 1 // 管理员

<<<<<<< HEAD
	//RolePassenger = 1 // 乘客
	//RoleDriver = 2 // 司机
	
=======
>>>>>>> 6b48252f6ab1759d304959c82788b9b5628b8942
)

// RoleName 角色中文名映射
var RoleName = map[int]string{
	RolePassenger: "乘客",
	//RoleDriver:    "司机",
	RoleAdmin: "管理员",
}
