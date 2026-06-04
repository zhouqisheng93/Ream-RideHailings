package init

import (
	"fmt"
	"taxi25k/common/config"
	"taxi25k/common/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"sync"
	"time"
)

var once sync.Once

func MysqlInit() {
	r1 := config.ConfigData.Mysql
	var err error
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		r1.User, r1.Password, r1.Host, r1.Port, r1.Database)
	once.Do(func() {
		config.DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err != nil {
			panic(err)
		}
	})
	fmt.Println("数据库连接成功")
	err = config.DB.AutoMigrate(
		&models.User{},           //用户表
		&models.Car{},            //汽车表
		&models.Order{},          //订单/下单表
		&models.Comment{},        //评价表
		&models.Driver{},         //司机表
		&models.Payment{},        //支付表
		&models.DriverDocument{}, //司机证件表
		&models.SafetyEvent{},    //安全事件表
		//&models.Message{}, //消息表
		&models.TimeLocation{},     //优惠卷表
		&models.CouponRecord{},     //优惠券发放记录表
		&models.Personnel{},        //统一人员基础表
		&models.Role{},             //角色表
		&models.UserRole{},         //用户角色关联表
		&models.DriverExt{},        //司机详情扩展表
		&models.Vehicle{},          //车辆信息表
		&models.ImportLog{},        //导入日志表
		&models.Permission{},       //接口权限配置表
		&models.IdempotencyLog{},   //幂等审计表
		&models.ReDispatchRecord{}, //改派链路记录表
		&models.TrackingRecord{},   //司机位置轨迹表
		&models.FixedRoute{},       //固定路线表
		&models.RouteWaypoint{},    //路线途经点表
		&models.RouteAssignment{},  //路线分配记录表
		&models.DriverShiftTask{},  //班次任务表
		&models.StationCheckIn{},   //站点签到记录表
	)
	if err != nil {
		panic(err)
	}
	fmt.Println("数据库迁移成功")

	// 为所有表添加 MySQL 表级注释（COMMENT ON TABLE）
	// 注意：某些表可能尚不存在（首次运行），用 IF EXISTS 避免报错
	setTableComments(config.DB)

	//// 创建联合索引：来源+状态+创建时间，用于订单组合搜索加速
	//// 注意：MySQL 不支持 CREATE INDEX IF NOT EXISTS，此处忽略索引已存在的错误
	//if err := config.DB.Exec("CREATE INDEX idx_order_full_search ON orders (source, order_status, created_at)").Error; err != nil {
	//	fmt.Printf("[INFO] 索引 idx_order_full_search 已存在，跳过创建: %v\n", err)
	//}
	//// 车牌号索引，用于关联查询加速
	//if err := config.DB.Exec("CREATE INDEX idx_car_plate_no ON cars (plate_no)").Error; err != nil {
	//	fmt.Printf("[INFO] 索引 idx_car_plate_no 已存在，跳过创建: %v\n", err)
	//}

	sqlDB, err := config.DB.DB()

	// SetMaxIdleConns 设置空闲连接池中连接的最大数量。
	sqlDB.SetMaxIdleConns(10)

	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetMaxOpenConns(100)

	// SetConnMaxLifetime 设置了可以重新使用连接的最大时间。
	sqlDB.SetConnMaxLifetime(time.Hour)
}

// setTableComments 为所有表添加表级注释
// 使用 ALTER TABLE xxx COMMENT = 'yyy' 语句，在 MySQL 层面提供表描述
func setTableComments(db *gorm.DB) {
	tableComments := map[string]string{
		// 用户体系
		"users":               "用户表（旧体系，Phone+Password登录）",
		"personnels":          "统一人员基础表（所有角色共用：员工/司机/调度/验票/乘客）",
		"roles":               "角色表（系统固定5大角色：员工/司机/调度/验票/乘客）",
		"user_roles":          "用户角色关联表（支持一人多角色）",
		"driver_details":      "司机详情扩展表（新体系，关联personnels）",

		// 司机与车辆
		"drivers":             "司机表（旧体系，直接存储司机信息）",
		"cars":                "车辆备案表（旧体系，司机关联车辆）",
		"vehicles":            "车辆信息表（新体系）",
		"driver_documents":    "司机证件表（驾驶证/行驶证/保险/年检/身份证）",
		"import_logs":         "数据导入日志表",
		"permissions":         "接口权限配置表（gRPC方法-角色映射）",

		// 订单与支付
		"orders":              "订单/下单表（打车订单核心，含行程及费用信息）",
		"payments":            "支付表（记录微信/支付宝/余额支付明细）",
		"re_dispatch_records": "改派链路记录表（记录每次改派的完整信息，形成可追溯的改派链）",
		"idempotency_logs":    "幂等审计表（防止取消订单等关键操作重复提交）",

		// 评价与安全
		"comments":            "评价表（支持乘客→司机/司机→乘客双向评价）",
		"safety_events":       "安全事件表（用户联系客服或一键报警记录）",

		// 优惠券
		"time_locations":      "优惠券定义表（含适用时间地点规则的JSON配置）",
		"coupon_record":       "优惠券发放记录表（跟踪每张券的领取/使用/过期状态）",

		// 位置追踪
		"tracking_records":    "司机位置轨迹记录表（冷数据，MySQL持久化存储）",

		// 固定路线
		"fixed_routes":        "固定路线表（管理端设定，含起点/终点/途经点/里程）",
		"route_waypoints":     "路线途经点表（固定路线上的顺序站点坐标集）",
		"route_assignments":   "路线分配记录表（为订单分配固定路线及司机）",

		// 班次任务
		"driver_shift_tasks":  "班次任务表（管理员给司机分配的固定班次，含路线/排班日期/发车时间）",
		"station_check_ins":   "站点签到记录表（班次任务中各站点的实际到达时间记录）",
	}

	for tableName, comment := range tableComments {
		sql := fmt.Sprintf("ALTER TABLE `%s` COMMENT = '%s'", tableName, comment)
		if err := db.Exec(sql).Error; err != nil {
			// 表可能尚不存在（首次运行），忽略错误
			fmt.Printf("[INFO] 表 `%s` 设置注释跳过: %v\n", tableName, err)
		}
	}
	fmt.Println("表注释设置完成")
}
