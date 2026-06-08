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
		&models.TimeLocation{}, //优惠卷表
		&models.CouponRecord{}, //优惠券发放记录表
		&models.Personnel{},    //统一人员基础表
		&models.Role{},         //角色表
		//用户角色关联表
		&models.DriverExt{},      //司机详情扩展表
		&models.Vehicle{},        //车辆信息表
		// ImportLog 由 Personnel.HasMany 自动迁移，无需单独传入
		&models.Permission{},     //接口权限配置表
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

	sqlDB, err := config.DB.DB()

	// SetMaxIdleConns 设置空闲连接池中连接的最大数量。
	sqlDB.SetMaxIdleConns(10)

	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetMaxOpenConns(100)

	// SetConnMaxLifetime 设置了可以重新使用连接的最大时间。
	sqlDB.SetConnMaxLifetime(time.Hour)
}
