package constant

const (
	DriverMinAge        = 18     // 司机最小注册年龄
	DriverMinDriveYears = 3      // 司机最低驾龄要求
	DriverStatusPending = 1      // 待审核
	DriverStatusOffline = 1      // 离线
	DefaultRadius       = 5000.0 // 默认最大派单半径：米
	MaxRadiusPeak       = 8000.0 // 高峰半径放宽：米
	MinDriverScore      = 60.0   // 最低准入分数
	DriverStatusOnline  = 1      // 司机在线
	DriverStatusBusy    = 2      // 司机忙碌
	OrderStatusCreated  = 1      // 订单新建
)

// 司机标签
const (
	TagNormal  = "normal"
	TagEnglish = "english"
	TagMedical = "medical"
)
