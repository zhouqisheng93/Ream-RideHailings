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

<<<<<<< HEAD
	//// ── 修复外键类型不匹配：先删除使用旧 bigint 列类型的关联表，再由 AutoMigrate 重建为 int unsigned ──
	//// 原因：gorm.Model.ID 是 uint → MySQL int unsigned，但之前错误地用了 type:bigint 导致外键创建失败(Error 1215)
	//dropTables := []string{"user_roles", "driver_details", "import_logs"}
	//for _, tbl := range dropTables {
	//	if config.DB.Migrator().HasTable(tbl) {
	//		config.DB.Exec("DROP TABLE IF EXISTS `" + tbl + "`")
	//		fmt.Printf("[FIX] 已删除旧表 %s（类型不匹配，将自动重建）\n", tbl)
	//	}
	//}
	//临时：删除外键约束冲突的表，让 AutoMigrate 用正确的类型重建
	// 先禁用外键检查，确保被引用的父表也能顺利删除
	config.DB.Exec("SET FOREIGN_KEY_CHECKS = 0")
=======
	//临时：删除外键约束冲突的表，让 AutoMigrate 用正确的类型重建
>>>>>>> dev_yao
	dropTables := []string{
		"common_addresses", "passenger_exts", "user_roles",
		"driver_details", "import_logs", "vehicles", "personnels",
	}
	for _, t := range dropTables {
		config.DB.Exec("DROP TABLE IF EXISTS " + t)
	}
<<<<<<< HEAD
	config.DB.Exec("SET FOREIGN_KEY_CHECKS = 1")
=======

>>>>>>> dev_yao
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
<<<<<<< HEAD
<<<<<<< HEAD
		&models.TimeLocation{},     //优惠卷表
		&models.CouponRecord{},     //优惠券发放记录表
		&models.Personnel{},        //统一人员基础表
		&models.UserRole{},         //用户角色关联表
		&models.DriverDetail{},     //司机详情扩展表
		&models.Vehicle{},          //车辆信息表
		&models.ImportLog{},        //导入日志表
		&models.Permission{},       //接口权限配置表
=======
		&models.TimeLocation{}, //优惠卷表
		&models.CouponRecord{}, //优惠券发放记录表
		&models.Personnel{},    //统一人员基础表
		&models.Role{},         //角色表
		//用户角色关联表
		&models.DriverExt{},      //司机详情扩展表
		&models.Vehicle{},        //车辆信息表
		// ImportLog 由 Personnel.HasMany 自动迁移，无需单独传入
		&models.Permission{},     //接口权限配置表
>>>>>>> dev_yxy
		&models.IdempotencyLog{},   //幂等审计表
		&models.ReDispatchRecord{}, //改派链路记录表
		&models.TrackingRecord{},   //司机位置轨迹表
<<<<<<< HEAD
		&models.FixedRoute{},       //固定路线表
		&models.RouteWaypoint{},    //路线途经点表
		&models.RouteAssignment{},  //路线分配记录表
		&models.DriverShiftTask{},  //班次任务表
		&models.StationCheckIn{},   //站点签到记录表
=======
		&models.TimeLocation{},           //优惠卷表
		&models.CouponRecord{},           //优惠券发放记录表
		&models.Personnel{},              //统一人员基础表
		&models.Role{},                   //角色表
		&models.UserRole{},               //用户角色关联表
		&models.DriverExt{},              //司机详情扩展表
		&models.Vehicle{},                //车辆信息表
		&models.ImportLog{},              //导入日志表
		&models.Permission{},             //接口权限配置表
		&models.IdempotencyLog{},         //幂等审计表
		&models.ReDispatchRecord{},       //改派链路记录表
		&models.TrackingRecord{},         //司机位置轨迹表
		&models.FloodReport{},            //道路积水上报表（report_flooding）
		&models.TrafficNotification{},    //交通预警通知表（push_traffic_notification）
		&models.TrafficRoute{},           //可选替代路线表（push_traffic_notification）
		&models.RainShelterPickupPoint{}, //避雨上车点推荐记录表（rain_shelter_pickup）
>>>>>>> dev_zx
=======
		&models.PassengerExt{},     //乘客扩展信息表
		&models.CommonAddress{},    //常用地址表
>>>>>>> dev_yao
	)
	if err != nil {
		panic(err)
	}
	fmt.Println("数据库迁移成功")

<<<<<<< HEAD
<<<<<<< HEAD
	//// 创建联合索引：来源+状态+创建时间，用于订单组合搜索加速
	//// 注意：MySQL 不支持 CREATE INDEX IF NOT EXISTS，此处忽略索引已存在的错误
	//if err := config.DB.Exec("CREATE INDEX idx_order_full_search ON orders (source, order_status, created_at)").Error; err != nil {
	//	fmt.Printf("[INFO] 索引 idx_order_full_search 已存在，跳过创建: %v\n", err)
	//}
	//// 车牌号索引，用于关联查询加速
	//if err := config.DB.Exec("CREATE INDEX idx_car_plate_no ON cars (plate_no)").Error; err != nil {
	//	fmt.Printf("[INFO] 索引 idx_car_plate_no 已存在，跳过创建: %v\n", err)
	//}

=======
>>>>>>> dev_yxy
=======
>>>>>>> dev_yao
	sqlDB, err := config.DB.DB()

	// SetMaxIdleConns 设置空闲连接池中连接的最大数量。
	sqlDB.SetMaxIdleConns(10)

	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetMaxOpenConns(100)

	// SetConnMaxLifetime 设置了可以重新使用连接的最大时间。
	sqlDB.SetConnMaxLifetime(time.Hour)
}
