package consts

var AmapKey = "4544925b52f79f1a5171767870d4bdfd" //高德地图客户端IP

const (
	APP_KEY  = "e10adc3949ba59abbe56e057f20f883e"
	MQURL    = "amqp://2310A:2310A@115.190.243.4:5672/2310A"
	ADDORDER = "ADDRODER"
)

// 角色常量
const (
	RoleEmployee   = 1 // 企业员工
	RolePassenger  = 2 // 乘客
	RoleDriver     = 3 // 司机
	RoleDispatcher = 4 // 调度员
	RoleInspector  = 5 // 验票员
)

// 角色名称映射
var RoleNameMap = map[int32]string{
	RoleEmployee:   "企业员工",
	RoleDriver:     "司机",
	RoleDispatcher: "调度员",
	RoleInspector:  "验票员",
	RolePassenger:  "乘客",
}
