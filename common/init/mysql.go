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

	//临时：删除外键约束冲突的表，让 AutoMigrate 用正确的类型重建
	dropTables := []string{
		"common_addresses", "passenger_exts", "user_roles",
		"driver_details", "import_logs", "vehicles", "personnels",
	}
	for _, t := range dropTables {
		config.DB.Exec("DROP TABLE IF EXISTS " + t)
	}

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
		&models.UserRole{},         //用户角色关联表
		&models.DriverDetail{},     //司机详情扩展表
		&models.Vehicle{},          //车辆信息表
		&models.ImportLog{},        //导入日志表
		&models.Permission{},       //接口权限配置表
		&models.IdempotencyLog{},   //幂等审计表
		&models.ReDispatchRecord{}, //改派链路记录表
		&models.TrackingRecord{},   //司机位置轨迹表
		&models.PassengerExt{},     //乘客扩展信息表
		&models.CommonAddress{},    //常用地址表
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
