package models

import (
	"errors"
	"fmt"
	"math"
	"time"

	pbo "taxi25k/common/proto/order"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	// 订单状态
	OrderStatusWaitingAccept = 1 // 待接单
	OrderStatusInTrip        = 2 // 行程中
	OrderStatusFinished      = 3 // 已完成，待支付或已支付看 PayStatus
	OrderStatusCanceled      = 4 // 已取消

	// 支付状态
	PayStatusWaiting  = 1 // 待支付
	PayStatusPaid     = 2 // 已支付
	PayStatusCanceled = 3 // 取消支付

	// 订单来源
	OrderSourceNormal  = 1 // 普通打车
	OrderSourceCarpool = 2 // 顺风车

	// 取消原因
	CancelReasonPlanChanged   = 1 // 行程有变
	CancelReasonWaitTooLong   = 2 // 等待太久
	CancelReasonDriverUnreach = 3 // 司机联系不上
	CancelReasonPriceTooHigh  = 4 // 价格过高
	CancelReasonMistake       = 5 // 误下单
	CancelReasonOther         = 6 // 其他

	// 改派原因
	ReDispatchReasonDriverReject   = 1 // 司机拒单
	ReDispatchReasonDriverTimeout  = 2 // 司机超时未接
	ReDispatchReasonPassengerReq   = 3 // 乘客要求改派
	ReDispatchReasonSystemDispatch = 4 // 系统调度

	// 行程子状态（TripStatus）— 用于细化"行程中(order_status=2)"阶段
	TripStatusHeading  = 1 // 前往中（司机接单后去接乘客）
	TripStatusBoarding = 2 // 载客中（乘客已上车，前往目的地）
	TripStatusArrived  = 3 // 已到达（司机已到达目的地，等待确认）
	TripStatusFinished = 4 // 行程结束（确认完成，触发结算）
)

const (
	orderBaseFare       = 8.0
	orderPricePerKM     = 2.5
	orderPricePerMinute = 0.5
)

type Order struct {
	gorm.Model
	OrderNo       string  `gorm:"type:varchar(100);comment:订单编号" json:"order_no"`
	UserId        int     `gorm:"type:int;comment:用户Id" json:"user_id"`
	DriverId      int     `gorm:"type:int;comment:司机Id" json:"driver_id"`
	CarId         int     `gorm:"type:int;comment:车辆Id" json:"car_id"`
	Source        int     `gorm:"type:int;default:1;comment:订单来源 1-普通打车 2-顺风车;index:idx_order_search,priority:1" json:"source"`
	StatusAddress string  `gorm:"type:varchar(255);comment:出发地" json:"status_address"`
	StartLng      float64 `gorm:"type:decimal(10,6);comment:出发经度" json:"start_lng"`
	EndAddress    string  `gorm:"type:varchar(255);comment:结束地方" json:"end_address"`
	EngLng        float64 `gorm:"type:decimal(10,6);comment:结束经度" json:"eng_lng"`
	EngLat        float64 `gorm:"type:decimal(10,6);comment:结束纬度"  json:"eng_lat"`
	StartLat      float64 `gorm:"type:decimal(10,6);comment:出发纬度"  json:"start_lat"`
	Distance      int     `gorm:"type:int;comment:行程里程（米）" json:"distance"`
	Duration      int     `gorm:"type:int;comment:行程时间（秒）" json:"duration"`
	EstimatePrice float64 `gorm:"type:decimal(10,2);comment:预估价格" json:"estimate_price"`
	ActualPrice   float64 `gorm:"type:decimal(10,2);comment:实际价格" json:"actual_price"`
	OrderStatus   int     `gorm:"type:int;comment:订单状态 1-待接单 2-行程中 3-已完成 4-已取消;index:idx_order_search,priority:2"`
	PayStatus     int     `gorm:"type:int;comment:支付宝状态 1-待支付 2-已支付 3-取消支付"`
	TripStatus    int     `gorm:"type:int;default:0;comment:行程子状态 0-未开始 1-前往中 2-载客中 3-已到达 4-行程结束" json:"trip_status"`
	DepartureTime int64   `gorm:"type:bigint;comment:出行时间(Unix时间戳)" json:"departure_time"`
	SpecialNeeds  string  `gorm:"type:varchar(500);comment:特殊需求" json:"special_needs"`
}

type OrderCartDate struct {
	OrderNo       string  `json:"order_no"`
	UserId        int     `json:"user_id"`
	StatusAddress string  `json:"status_address"`
	StartLng      float64 `json:"start_lng"`
	StartLat      float64 `json:"start_lat"`
	EstimatePrice float64 `json:"estimate_price"`
}

func (o *Order) CreateOrder(db *gorm.DB) error {
	return db.Debug().Create(o).Error
}

func (o *Order) FindDateByOrderNo(db *gorm.DB, id int64) error {
	return db.Debug().Where("id = ?", id).Find(o).Error
}

func (o *Order) UpdateOrderStatus(tx *gorm.DB) error {
	return tx.Updates(o).Error
}

/*
财务管理搜索全部订单
*/
func (o *Order) FindOrder(db *gorm.DB, r *pbo.FinancialControlReq) []Order {
	list := []Order{}
	tx := db.Debug().Model(&Order{})
	ent, _ := time.Parse("2006-01-02 15:04:05", r.EndTime)
	Ait, _ := time.Parse("2006-01-02 15:04:05", r.AirTime)
	if r.EndTime != "" {
		tx.Where("created_at < ?", ent)
	}
	if r.AirTime != "" {
		tx.Where("created_at > ?", Ait)
	}
	if r.Status != 0 {
		tx.Where("order_status = ?", r.Status)
	}
	tx.Debug().Model(&Order{}).Find(&list)
	return list
}

// 查询订单详细
func (o *Order) FindOrderDetails(db *gorm.DB, no string) error {
	return db.Debug().Where("order_no=?", no).Find(&o).Error
}

func (o *Order) UpOrder(db *gorm.DB) error {
	return db.Debug().Updates(&o).Error
}

// 查询一天的订单
func (o *Order) FindOrderScheduled(db *gorm.DB, i int64, startTime time.Time, endTime time.Time) []Order {
	list := []Order{}
	db.Debug().Where("created_at > ? and created_at < ? and user_id = ?", startTime, endTime, i).Find(&list)
	return list
}

func CalculateOrderPrice(distanceMeter, durationSecond int) float64 {
	if distanceMeter < 0 {
		distanceMeter = 0
	}
	if durationSecond < 0 {
		durationSecond = 0
	}

	distanceFee := float64(distanceMeter) / 1000 * orderPricePerKM
	durationFee := float64(durationSecond) / 60 * orderPricePerMinute
	price := orderBaseFare + distanceFee + durationFee
	return math.Round(price*100) / 100
}

func (o *Order) FindByID(db *gorm.DB, id int64) error {
	return db.Debug().Where("id = ?", id).First(o).Error
}

func (o *Order) FindByIDForUpdate(tx *gorm.DB, id int64) error {
	return tx.Debug().Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(o).Error
}

func (o *Order) AcceptByDriver(tx *gorm.DB, driverID, carID int) error {
	if o.ID == 0 {
		return errors.New("订单不存在")
	}
	if driverID <= 0 {
		return errors.New("司机ID不合法")
	}
	if o.OrderStatus != OrderStatusWaitingAccept {
		return fmt.Errorf("订单当前状态为%d，不允许接单", o.OrderStatus)
	}

	err := o.updateColumns(tx, map[string]interface{}{
		"driver_id":    driverID,
		"car_id":       carID,
		"order_status": OrderStatusInTrip,
		"pay_status":   PayStatusWaiting,
	})
	if err != nil {
		return err
	}

	o.DriverId = driverID
	o.CarId = carID
	o.OrderStatus = OrderStatusInTrip
	o.PayStatus = PayStatusWaiting
	return nil
}

func (o *Order) FinishTrip(tx *gorm.DB, endLng, endLat float64, distanceMeter, durationSecond int) (float64, error) {
	if o.ID == 0 {
		return 0, errors.New("订单不存在")
	}
	if o.OrderStatus != OrderStatusInTrip {
		return 0, fmt.Errorf("订单当前状态为%d，不允许完成行程", o.OrderStatus)
	}
	if distanceMeter <= 0 || durationSecond <= 0 {
		return 0, errors.New("行程里程或时长不合法")
	}

	actualPrice := CalculateOrderPrice(distanceMeter, durationSecond)
	err := o.updateColumns(tx, map[string]interface{}{
		"eng_lng":      endLng,
		"eng_lat":      endLat,
		"distance":     distanceMeter,
		"duration":     durationSecond,
		"actual_price": actualPrice,
		"order_status": OrderStatusFinished,
		"pay_status":   PayStatusWaiting,
	})
	if err != nil {
		return 0, err
	}

	o.EngLng = endLng
	o.EngLat = endLat
	o.Distance = distanceMeter
	o.Duration = durationSecond
	o.ActualPrice = actualPrice
	o.OrderStatus = OrderStatusFinished
	o.PayStatus = PayStatusWaiting
	return actualPrice, nil
}

func (o *Order) Pay(tx *gorm.DB) error {
	if o.ID == 0 {
		return errors.New("订单不存在")
	}
	if o.OrderStatus != OrderStatusFinished {
		return fmt.Errorf("订单当前状态为%d，不允许支付", o.OrderStatus)
	}
	if o.PayStatus != PayStatusWaiting {
		return fmt.Errorf("订单支付状态为%d，不允许重复支付", o.PayStatus)
	}

	err := o.updateColumns(tx, map[string]interface{}{
		"pay_status": PayStatusPaid,
	})
	if err != nil {
		return err
	}

	o.PayStatus = PayStatusPaid
	return nil
}

func (o *Order) Cancel(tx *gorm.DB) error {
	if o.ID == 0 {
		return errors.New("订单不存在")
	}
	if o.OrderStatus == OrderStatusFinished || o.PayStatus == PayStatusPaid {
		return errors.New("已完成或已支付订单不允许取消")
	}
	if o.OrderStatus == OrderStatusCanceled {
		return errors.New("订单已取消")
	}

	err := o.updateColumns(tx, map[string]interface{}{
		"order_status": OrderStatusCanceled,
		"pay_status":   PayStatusCanceled,
	})
	if err != nil {
		return err
	}

	o.OrderStatus = OrderStatusCanceled
	o.PayStatus = PayStatusCanceled
	return nil
}

func (o *Order) updateColumns(tx *gorm.DB, columns map[string]interface{}) error {
	if o.ID == 0 {
		return errors.New("订单不存在")
	}
	return tx.Debug().Model(&Order{}).Where("id = ?", o.ID).Updates(columns).Error
}

// UpdateTripStatus 更新行程子状态（司机上报行程阶段）
// targetStatus: 1-前往中 2-载客中 3-已到达 4-行程结束
// 状态只能逐级递增，不允许跳跃或回退
func (o *Order) UpdateTripStatus(tx *gorm.DB, targetStatus int) error {
	if o.ID == 0 {
		return errors.New("订单不存在")
	}
	if o.OrderStatus != OrderStatusInTrip {
		return fmt.Errorf("订单当前状态为%d，不允许更新行程子状态（仅行程中订单可操作）", o.OrderStatus)
	}
	if targetStatus < TripStatusHeading || targetStatus > TripStatusFinished {
		return fmt.Errorf("行程子状态无效（取值1-4）")
	}
	// 状态只能递增
	if targetStatus < o.TripStatus {
		return fmt.Errorf("行程状态只能向前推进，当前为%d，目标为%d", o.TripStatus, targetStatus)
	}
	// 不允许原地踏步
	if targetStatus == o.TripStatus {
		return fmt.Errorf("行程状态已为%d，无需重复更新", o.TripStatus)
	}
	// 不允许跳跃（必须逐级推进）
	if targetStatus > o.TripStatus+1 {
		return fmt.Errorf("行程状态不允许跳跃，请先从%d更新到%d", o.TripStatus, o.TripStatus+1)
	}

	updateMap := map[string]interface{}{
		"trip_status": targetStatus,
	}

	// 当目标状态为"行程结束"时，同步将订单主状态设为已完成
	if targetStatus == TripStatusFinished {
		updateMap["order_status"] = OrderStatusFinished
	}

	err := o.updateColumns(tx, updateMap)
	if err != nil {
		return err
	}

	o.TripStatus = targetStatus
	if targetStatus == TripStatusFinished {
		o.OrderStatus = OrderStatusFinished
	}
	return nil
}

// GetTripStatusDesc 行程子状态转中文描述
func GetTripStatusDesc(status int) string {
	switch status {
	case TripStatusHeading:
		return "前往中"
	case TripStatusBoarding:
		return "载客中"
	case TripStatusArrived:
		return "已到达"
	case TripStatusFinished:
		return "行程结束"
	default:
		return "未知状态"
	}
}

// GetNextAction 获取下一步操作指引
func GetNextAction(currentStatus int) string {
	switch currentStatus {
	case TripStatusHeading:
		return "请到达乘客上车点后，更新为'载客中'"
	case TripStatusBoarding:
		return "请到达目的地后，更新为'已到达'"
	case TripStatusArrived:
		return "请确认行程结束后，更新为'行程结束'以触发结算"
	case TripStatusFinished:
		return "行程已结束，请等待乘客支付"
	default:
		return "请开始行程"
	}
}
