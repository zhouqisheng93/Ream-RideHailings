package bao

const (
	DriverMinAge = 18 // 司机最小注册年龄
	//DriverMinDriveYears = 3      // 司机最低驾龄要求
	//DefaultRadius       = 5000.0 // 默认最大派单半径：米
	//MaxRadiusPeak       = 8000.0 // 高峰半径放宽：米
)

// 司机审核状态
const (
	DriverStatusPending  = 1 // 待审核
	DriverStatusApproved = 2 // 正常（审核通过）
	DriverStatusBanned   = 3 // 封禁
	DriverStatusResigned = 4 // 离职
)

// 司机在线状态
const (
	DriverOnlineOffline   = 1 // 离线
	DriverOnlineOnline    = 2 // 在线
	DriverOnlineOnTrip    = 3 // 接单中
)

// 车辆审核状态
const (
	CarStatusPending  = 1 // 待审核
	CarStatusApproved = 2 // 审核通过
	CarStatusRejected = 3 // 审核驳回
	CarStatusDisabled = 4 // 禁用
)

// 合规审核动作
const (
	AuditActionSubmit = 1 // 提交审核
	AuditActionPass   = 2 // 审核通过
	AuditActionReject = 3 // 审核驳回
)

const (
	NACOS_HOST              = "115.190.236.195"
	NACOS_PORT              = 8848
	NACOS_NAMESPACE_ID      = "public"
	NACOS_GROUP             = "DEFAULT_GROUP"
	NACOS_GRPC_SERVCIE_NAME = "grpc_service_nacos_user"
)
