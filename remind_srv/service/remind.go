package service

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"taxi25k/RabbitMQ"
	"taxi25k/common/config"
	"taxi25k/common/models"
)

// 提醒阈值天数：到期前30天、15天、7天、3天、1天、过期当天触发
var remindThresholds = []int{30, 15, 7, 3, 1}

// RemindType 提醒类型
type RemindType string

const (
	RemindInspection  RemindType = "inspection"  // 车辆年检
	RemindInsurance   RemindType = "insurance"   // 车辆保险
	RemindMaintenance RemindType = "maintenance" // 车辆保养/维修
)

// RemindMessage 发送到提醒队列的消息结构
type RemindMessage struct {
	DriverID            int    `json:"driver_id"`
	DriverPhone         string `json:"driver_phone"`
	DriverName          string `json:"driver_name"`
	PlateNo             string `json:"plate_no"`
	CarBrand            string `json:"car_brand"`
	CarModel            string `json:"car_model"`
	RemindType          string `json:"remind_type"` // inspection / insurance / maintenance
	ExpireDate          string `json:"expire_date"`
	DaysLeft            int    `json:"days_left"`
	Message             string `json:"message"`
	CreatedAt           int64  `json:"created_at"`
	InspectionExpireAt  string `json:"inspection_expire_at,omitempty"`
	InsuranceExpireAt   string `json:"insurance_expire_at,omitempty"`
	MaintenanceExpireAt string `json:"maintenance_expire_at,omitempty"`
}

// RemindScanner 提醒扫描器
type RemindScanner struct {
	remindQueue string // RabbitMQ 提醒消息队列
	triggerKey  string // Redis Pub/Sub 触发通道
}

// NewRemindScanner 创建扫描器实例
func NewRemindScanner() *RemindScanner {
	return &RemindScanner{
		remindQueue: "2310A_remind_queue",
		triggerKey:  "channel:remind_trigger",
	}
}

// Start 启动扫描器（定时扫描 + 触发监听）
func (rs *RemindScanner) Start() {
	log.Println("[提醒扫描器] 启动...")

	// 1. 启动定时扫描（启动后10秒首次执行，之后每6小时检查一次窗口期）
	go rs.startTicker()

	// 2. 启动 Redis Pub/Sub 触发监听
	go rs.startTriggerSub()
}

// startTicker 定时扫描器
func (rs *RemindScanner) startTicker() {
	// 启动后延迟10秒执行首次扫描
	time.Sleep(10 * time.Second)
	log.Println("[提醒扫描器] 首次扫描开始")
	rs.RunOnce()

	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		now := time.Now()
		h := now.Hour()
		// 窗口期：8:00~9:00 或 14:00~15:00 执行
		if (h >= 8 && h < 9) || (h >= 14 && h < 15) {
			log.Printf("[提醒扫描器] 定时扫描 %s", now.Format("2006-01-02 15:04"))
			rs.RunOnce()
		}
	}
}

// RunOnce 执行一次全量扫描
func (rs *RemindScanner) RunOnce() {
	log.Println("[提醒扫描器] 执行全量扫描...")

	var cars []models.Car
	// 只查询审核通过的车辆（status=2）
	if err := config.DB.Where("status = ?", 2).Find(&cars).Error; err != nil {
		log.Printf("[提醒扫描器] 查询车辆列表失败: %v", err)
		return
	}

	log.Printf("[提醒扫描器] 共查询到 %d 辆已通过审核的车辆", len(cars))

	today := time.Now().Format("2006-01-02")
	published := 0

	for _, car := range cars {
		if car.InspectionExpireAt != "" {
			if rs.evaluateAndPublish(car, RemindInspection, car.InspectionExpireAt, today) {
				published++
			}
		}
		if car.InsuranceExpireAt != "" {
			if rs.evaluateAndPublish(car, RemindInsurance, car.InsuranceExpireAt, today) {
				published++
			}
		}
		if car.MaintenanceExpireAt != "" {
			if rs.evaluateAndPublish(car, RemindMaintenance, car.MaintenanceExpireAt, today) {
				published++
			}
		}
	}

	log.Printf("[提醒扫描器] 全量扫描完成，共推送 %d 条提醒", published)
}

// ScanForDriver 扫描单个司机的到期提醒
func (rs *RemindScanner) ScanForDriver(driverID int) {
	var car models.Car
	if err := config.DB.Where("driver_id = ?", driverID).First(&car).Error; err != nil {
		log.Printf("[提醒扫描器] 查询司机[%d]车辆失败: %v", driverID, err)
		return
	}

	today := time.Now().Format("2006-01-02")
	published := 0

	if car.InspectionExpireAt != "" {
		if rs.evaluateAndPublish(car, RemindInspection, car.InspectionExpireAt, today) {
			published++
		}
	}
	if car.InsuranceExpireAt != "" {
		if rs.evaluateAndPublish(car, RemindInsurance, car.InsuranceExpireAt, today) {
			published++
		}
	}
	if car.MaintenanceExpireAt != "" {
		if rs.evaluateAndPublish(car, RemindMaintenance, car.MaintenanceExpireAt, today) {
			published++
		}
	}

	log.Printf("[提醒扫描器] 司机[%d]扫描完成，推送 %d 条提醒", driverID, published)
}

// evaluateAndPublish 评估到期日并决定是否推送提醒
// 返回 true 表示已推送
func (rs *RemindScanner) evaluateAndPublish(car models.Car, remindType RemindType, expireDate, today string) bool {
	expireTime, err := time.Parse("2006-01-02", expireDate)
	if err != nil {
		log.Printf("[提醒扫描器] 日期解析失败[%s]: %v", expireDate, err)
		return false
	}

	todayTime, _ := time.Parse("2006-01-02", today)
	daysLeft := int(expireTime.Sub(todayTime).Hours() / 24)

	// 判断是否在提醒阈值内
	matchedDays := 0
	isMatch := false

	for _, t := range remindThresholds {
		if daysLeft == t {
			matchedDays = t
			isMatch = true
			break
		}
	}
	// 到期当天
	if daysLeft == 0 {
		matchedDays = 0
		isMatch = true
	}
	// 已过期：每天提醒一次
	if daysLeft < 0 {
		matchedDays = daysLeft
		isMatch = true
	}

	if !isMatch {
		return false
	}

	// Redis 去重：同一天相同司机+类型+阈值只提醒一次
	dedupKey := fmt.Sprintf("remind_dedup:%s:%d:%s:%d", today, car.DriverId, remindType, matchedDays)
	exists, _ := config.RDB.Exists(config.Ctx, dedupKey).Result()
	if exists > 0 {
		return false
	}

	// 查询司机信息
	var driver models.Driver
	if err := config.DB.First(&driver, car.DriverId).Error; err != nil {
		log.Printf("[提醒扫描器] 查询司机[%d]失败: %v", car.DriverId, err)
		return false
	}

	// 构造并推送消息
	msg := rs.buildMessage(&driver, &car, string(remindType), expireDate, daysLeft)
	if err := rs.publishRemind(msg); err != nil {
		log.Printf("[提醒扫描器] 推送提醒失败: %v", err)
		return false
	}

	// 记录 Redis 去重标记（有效期24小时）
	config.RDB.Set(config.Ctx, dedupKey, 1, 24*time.Hour)
	log.Printf("[提醒扫描器] 已推送: 司机[%d] %s %s 剩余%d天", driver.ID, car.PlateNo, remindType, daysLeft)
	return true
}

// buildMessage 构造提醒消息文本
func (rs *RemindScanner) buildMessage(driver *models.Driver, car *models.Car, remindType, expireDate string, daysLeft int) *RemindMessage {
	typeName := "车辆年检"
	switch remindType {
	case "insurance":
		typeName = "车辆保险"
	case "maintenance":
		typeName = "车辆保养/维修"
	}

	var msg string
	switch {
	case daysLeft < 0:
		msg = fmt.Sprintf("⚠️ 紧急提醒：您的%s已于%s到期，已过期%d天，请立即停止运营并办理续期！",
			typeName, expireDate, -daysLeft)
	case daysLeft == 0:
		msg = fmt.Sprintf("⚠️ 紧急提醒：您的%s将于今天到期，请立即办理！", typeName)
	case daysLeft == 1:
		msg = fmt.Sprintf("⚠️ 提醒：您的%s将于明天到期，请尽快办理！", typeName)
	case daysLeft <= 7:
		msg = fmt.Sprintf("⚡ 提醒：您的%s将于%d天后到期（%s），请抓紧安排办理！",
			typeName, daysLeft, expireDate)
	default:
		msg = fmt.Sprintf("📌 提醒：您的%s将于%d天后到期（%s），请提前安排办理。",
			typeName, daysLeft, expireDate)
	}

	return &RemindMessage{
<<<<<<< HEAD
		DriverID:            int(driver.ID),
		DriverPhone:         driver.Phone,
		DriverName:          driver.Name,
		PlateNo:             car.PlateNo,
		CarBrand:            car.CarBrand,
		CarModel:            car.CarModel,
		RemindType:          remindType,
		ExpireDate:          expireDate,
		DaysLeft:            daysLeft,
		Message:             msg,
		CreatedAt:           time.Now().UnixMilli(),
		InspectionExpireAt:  car.InspectionExpireAt,
		InsuranceExpireAt:   car.InsuranceExpireAt,
		MaintenanceExpireAt: car.MaintenanceExpireAt,
=======
		DriverID:    int(driver.ID),
		DriverPhone: driver.Phone,
		DriverName:  driver.Name,
		PlateNo:     car.PlateNo,
		CarBrand:    car.CarBrand,
		CarModel:    car.CarModel,
		RemindType:  remindType,
		ExpireDate:  expireDate,
		DaysLeft:    daysLeft,
		Message:     msg,
		CreatedAt:   time.Now().UnixMilli(),
>>>>>>> 6b48252f6ab1759d304959c82788b9b5628b8942
	}
}

// publishRemind 推送提醒消息到 RabbitMQ 提醒队列
func (rs *RemindScanner) publishRemind(msg *RemindMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化提醒消息失败: %w", err)
	}

	rabbitmq := RabbitMQ.NewRabbitMQSimple(rs.remindQueue)
	defer rabbitmq.Destory()
	rabbitmq.PublishSimple(string(data))
	return nil
}

// startTriggerSub 启动 Redis Pub/Sub 监听触发信号
func (rs *RemindScanner) startTriggerSub() {
	pubsub := config.RDB.Subscribe(config.Ctx, rs.triggerKey)
	defer pubsub.Close()

	// 等待通道就绪
	_, err := pubsub.Receive(config.Ctx)
	if err != nil {
		log.Printf("[提醒扫描器] Redis Pub/Sub 连接失败: %v", err)
		return
	}

	log.Printf("[提醒扫描器] Redis Pub/Sub 触发监听已就绪 (channel: %s)", rs.triggerKey)

	ch := pubsub.Channel()
	for msg := range ch {
		var trigger struct {
			Action   string `json:"action"`
			DriverID int    `json:"driver_id,omitempty"`
		}
		if err := json.Unmarshal([]byte(msg.Payload), &trigger); err != nil {
			log.Printf("[提醒扫描器] 解析触发消息失败: %v", err)
			continue
		}

		log.Printf("[提醒扫描器] 收到触发信号: action=%s, driver_id=%d", trigger.Action, trigger.DriverID)
		switch trigger.Action {
		case "scan_all":
			rs.RunOnce()
		case "scan_driver":
			if trigger.DriverID > 0 {
				rs.ScanForDriver(trigger.DriverID)
			}
		}
	}
}

// PublishTrigger 向 Redis Pub/Sub 发布触发信号（由 API Gateway 调用）
func PublishTrigger(action string, driverID int) error {
	trigger := map[string]interface{}{
		"action":    action,
		"driver_id": driverID,
	}
	data, err := json.Marshal(trigger)
	if err != nil {
		return fmt.Errorf("序列化触发信号失败: %w", err)
	}
	return config.RDB.Publish(config.Ctx, "channel:remind_trigger", string(data)).Err()
}
