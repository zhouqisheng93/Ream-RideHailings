// Package service — order-srv 业务逻辑层。
//
// pay.go 实现打车场景的完整支付业务流程，模拟高德打车的支付闭环:
//
// 支付流程:
//
//	行程结束 → CompleteOrder(计算实际费用, 生成付款单)
//	     ↓
//	发起支付 → InitiatePayment(调用支付宝, 获得支付链接)
//	     ↓
//	用户支付 → (支付宝异步通知) → ProcessPaymentCallback(更新状态)
//	     ↓
//	支付完成 → 司机收款, 平台抽成
//
// 数据流:
//
//	Order (订单)           ── 订单主表，记录行程信息
//	Payment (支付记录)     ── 支付明细，每笔支付对应一条记录
//	Order.PayStatus        ── 订单支付状态流转: 1待支付 → 2已支付 → 3取消支付
package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"taxi25k/common/config"
	"taxi25k/common/models"
	"taxi25k/common/pkg"
	pbo "taxi25k/common/proto/order"
	"time"

	"gorm.io/gorm"
)

// OrderSettle 司机完成行程后结算订单金额
func (s *Service) OrderSettle(ctx context.Context, r *pbo.OrderSettleReq) (*pbo.OrderSettleResp, error) {
	if r.OrderId <= 0 {
		return nil, errors.New("订单ID不合法")
	}
	if r.DriverId <= 0 {
		return nil, errors.New("司机ID不合法")
	}
	if !validLngLat(r.EndLng, r.EndLat) {
		return nil, errors.New("结束经纬度不合法")
	}
	if r.Distance <= 0 || r.Duration <= 0 {
		return nil, errors.New("行程里程或时长不合法")
	}

	tx := config.DB.Begin()
	if tx.Error != nil {
		return nil, errors.New("订单事务开启失败")
	}

	var order models.Order
	if err := order.FindByIDForUpdate(tx, r.OrderId); err != nil {
		tx.Rollback()
		return nil, errors.New("订单不存在或查询失败")
	}
	if order.DriverId != int(r.DriverId) {
		tx.Rollback()
		return nil, errors.New("司机与订单不匹配")
	}
	var driver models.Driver
	if err := driver.FindDriverByID(tx, r.DriverId); err != nil {
		tx.Rollback()
		return nil, errors.New("司机查询失败")
	}
	if driver.ID == 0 {
		tx.Rollback()
		return nil, errors.New("司机不存在")
	}

	actualPrice, err := order.FinishTrip(tx, r.EndLng, r.EndLat, int(r.Distance), int(r.Duration))
	if err != nil {
		tx.Rollback()
		return nil, err
	}
	driver.CurrentLng = r.EndLng
	driver.CurrentLat = r.EndLat
	driver.OnlineStatus = 2
	if err := driver.UpdateDriverStatus(tx); err != nil {
		tx.Rollback()
		return nil, errors.New("司机状态更新失败")
	}
	if err := tx.Commit().Error; err != nil {
		return nil, errors.New("订单结算事务提交失败")
	}

	return &pbo.OrderSettleResp{
		Code:        200,
		Message:     "订单结算成功",
		OrderId:     r.OrderId,
		OrderStatus: int64(order.OrderStatus),
		PayStatus:   int64(order.PayStatus),
		ActualPrice: float32(actualPrice),
	}, nil
}

// OrderPay 乘客支付已结算订单
func (s *Service) OrderPay(ctx context.Context, r *pbo.OrderPayReq) (*pbo.OrderPayResp, error) {
	if r.OrderId <= 0 {
		return nil, errors.New("订单ID不合法")
	}
	if r.UserId <= 0 {
		return nil, errors.New("用户ID不合法")
	}

	tx := config.DB.Begin()
	if tx.Error != nil {
		return nil, errors.New("订单事务开启失败")
	}

	var order models.Order
	if err := order.FindByIDForUpdate(tx, r.OrderId); err != nil {
		tx.Rollback()
		return nil, errors.New("订单不存在或查询失败")
	}
	if order.UserId != int(r.UserId) {
		tx.Rollback()
		return nil, errors.New("用户与订单不匹配")
	}
	if err := order.Pay(tx); err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Commit().Error; err != nil {
		return nil, errors.New("订单支付事务提交失败")
	}

	return &pbo.OrderPayResp{
		Code:        200,
		Message:     "订单支付成功",
		OrderId:     r.OrderId,
		OrderStatus: int64(order.OrderStatus),
		PayStatus:   int64(order.PayStatus),
		ActualPrice: float32(order.ActualPrice),
	}, nil
}

// OrderCancel 乘客取消未完成订单
func (s *Service) OrderCancel(ctx context.Context, r *pbo.OrderCancelReq) (*pbo.OrderCancelResp, error) {
	if r.OrderId <= 0 {
		return nil, errors.New("订单ID不合法")
	}
	if r.UserId <= 0 {
		return nil, errors.New("用户ID不合法")
	}

	tx := config.DB.Begin()
	if tx.Error != nil {
		return nil, errors.New("订单事务开启失败")
	}

	var order models.Order
	if err := order.FindByIDForUpdate(tx, r.OrderId); err != nil {
		tx.Rollback()
		return nil, errors.New("订单不存在或查询失败")
	}
	if order.UserId != int(r.UserId) {
		tx.Rollback()
		return nil, errors.New("用户与订单不匹配")
	}
	if err := order.Cancel(tx); err != nil {
		tx.Rollback()
		return nil, err
	}
	if order.DriverId > 0 {
		var driver models.Driver
		if err := driver.FindDriverByID(tx, int64(order.DriverId)); err != nil {
			tx.Rollback()
			return nil, errors.New("司机查询失败")
		}
		if driver.ID != 0 {
			driver.OnlineStatus = 2
			if err := driver.UpdateDriverStatus(tx); err != nil {
				tx.Rollback()
				return nil, errors.New("司机状态更新失败")
			}
		}
	}
	if err := tx.Commit().Error; err != nil {
		return nil, errors.New("订单取消事务提交失败")
	}

	return &pbo.OrderCancelResp{
		Code:        200,
		Message:     "订单取消成功",
		OrderId:     r.OrderId,
		OrderStatus: int64(order.OrderStatus),
		PayStatus:   int64(order.PayStatus),
	}, nil
}

func validLngLat(lng, lat float64) bool {
	return lng >= -180 && lng <= 180 && lat >= -90 && lat <= 90

}

// ===== 常量 =====

const (
	// 支付方式
	PayTypeWechat  = 1 // 微信支付
	PayTypeAlipay  = 2 // 支付宝
	PayTypeBalance = 3 // 余额支付

	// 支付状态（Payment表）
	PayStatusPending = 0 // 待支付
	PayStatusSuccess = 1 // 支付成功
	PayStatusFailed  = 2 // 支付失败
	PayStatusRefund  = 3 // 已退款

	// 订单支付状态（Order表）
	OrderPayPending = 1 // 待支付
	OrderPayPaid    = 2 // 已支付
	OrderPayCancel  = 3 // 取消支付

	// 订单状态
	OrderStatusPending  = 1 // 待接单
	OrderStatusDriving  = 2 // 行程中
	OrderStatusComplete = 3 // 已完成
	OrderStatusCancel   = 4 // 已取消

	// 平台抽成比例 (20%)
	PlatformFeeRate = 0.20
)

// ===== 计价常量 =====

// 夜间时段 (23:00 ~ 05:59) 加价系数
const (
	NightStartHour = 23
	NightEndHour   = 6

	// 不同车型的计价配置
	NormalFarePerKM    = 2.0  // 普通车: 2元/公里
	PremiumFarePerKM   = 3.5  // 专车: 3.5元/公里
	BaseKM             = 3.0  // 起步里程(公里)
	BasePrice          = 10.0 // 起步价(元)
	MinPrice           = 12.0 // 最低消费(元)
	NightSurchargeRate = 0.3  // 夜间加价30%
	DurationFeePerMin  = 0.5  // 时长费 0.5元/分钟
)

// ===== 支付业务结构体 =====

// PaymentBusiness 支付业务层，管理打车场景的完整支付生命周期。
//
// 职责范围:
//   - 行程结束后计算实际费用，生成付款单
//   - 发起支付宝/微信支付
//   - 处理支付异步回调通知
//   - 查询支付详情
//   - 司机收入结算与平台抽成
type PaymentBusiness struct {
}

// NewPaymentBusiness 创建支付业务实例。
func NewPaymentBusiness() *PaymentBusiness {
	return &PaymentBusiness{}
}

// ===== 1. 行程结束 → 生成付款单 =====

// CompleteOrder 行程结束结算。
//
// 模拟高德打车"行程结束"流程:
//  1. 校验订单状态（必须是行程中）
//  2. 根据实际行驶距离计算实际价格（考虑夜间加价、时长费）
//  3. 更新 Order 表: actual_price, order_status=3(已完成), pay_status=1(待支付)
//  4. 创建 Payment 记录: 总金额、平台抽成、司机收入
//
// 计价公式:
//
//	实际价格 = max(起步价, 里程费 + 时长费 + 夜间附加费 + 过路费)
//	平台抽成 = 实际价格 × 20%
//	司机收入 = 实际价格 - 平台抽成
func (b *PaymentBusiness) CompleteOrder(ctx context.Context, orderNo string, actualMeters int32, actualSeconds int32) (*models.Payment, error) {
	// 1. 查询订单
	var order models.Order
	if err := config.DB.Where("order_no = ?", orderNo).First(&order).Error; err != nil {
		return nil, fmt.Errorf("订单不存在: %s", orderNo)
	}

	// 2. 校验状态: 只有行程中(2)才能结束
	if order.OrderStatus != OrderStatusDriving {
		return nil, fmt.Errorf("订单状态不允许完成: 当前状态=%d", order.OrderStatus)
	}

	// 3. 计算实际价格
	distanceKM := float64(actualMeters) / 1000.0
	durationMin := float64(actualSeconds) / 60.0

	actualPrice := CalcActualFare(distanceKM, durationMin, false, 0)

	// 4. 计算平台抽成与司机收入
	platformFee := math.Round(actualPrice*PlatformFeeRate*100) / 100
	driverIncome := math.Round((actualPrice-platformFee)*100) / 100

	// 5. 事务更新: Order + Payment
	var payment models.Payment
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		// 5a. 更新订单
		if err := tx.Model(&order).Updates(map[string]interface{}{
			"actual_price": actualPrice,
			"order_status": OrderStatusComplete,
			"pay_status":   OrderPayPending,
			"distance":     int(actualMeters),
			"duration":     int(actualSeconds),
		}).Error; err != nil {
			return err
		}

		// 5b. 创建支付记录
		payment = models.Payment{
			OrderID:      int(order.ID),
			OrderNo:      order.OrderNo,
			UserID:       order.UserId,
			DriverID:     order.DriverId,
			TotalAmount:  actualPrice,
			PayAmount:    0, // 待支付
			PayType:      0, // 未选择
			PayStatus:    PayStatusPending,
			PlatformFee:  platformFee,
			DriverIncome: driverIncome,
		}
		return tx.Create(&payment).Error
	})
	if err != nil {
		return nil, fmt.Errorf("订单结算失败: %w", err)
	}

	log.Printf("[支付] 订单 %s 行程结束，实际金额=%.2f，平台抽成=%.2f，司机收入=%.2f",
		orderNo, actualPrice, platformFee, driverIncome)

	return &payment, nil
}

// ===== 2. 发起支付（改造 InitiatePayment） =====

// InitiatePayment 发起支付。
//
// 模拟高德打车支付发起流程:
//  1. 校验订单状态（必须是已完成且待支付）
//  2. 查询 Payment 记录
//  3. 更新支付方式和支付金额
//  4. 调用支付宝/微信获取支付链接
//  5. 返回支付URL给前端
//
// 支付方式:
//
//	1-微信支付  2-支付宝  3-余额支付
func (b *PaymentBusiness) InitiatePayment(ctx context.Context, orderNo string, userID int32, payType int32) (string, error) {
	// 1. 查询订单
	var order models.Order
	if err := config.DB.Where("order_no = ? AND user_id = ?", orderNo, userID).First(&order).Error; err != nil {
		return "", errors.New("订单不存在")
	}

	// 2. 校验支付状态
	if order.PayStatus != OrderPayPending {
		return "", fmt.Errorf("订单当前不支持支付: pay_status=%d", order.PayStatus)
	}

	// 3. 查询 Payment 记录
	var payment models.Payment
	if err := config.DB.Where("order_no = ?", orderNo).First(&payment).Error; err != nil {
		// 如果没有支付记录, 自动计算并创建
		distanceKM := float64(order.Distance) / 1000.0
		durationMin := float64(order.Duration) / 60.0
		actualPrice := CalcActualFare(distanceKM, durationMin, false, 0)
		platformFee := math.Round(actualPrice*PlatformFeeRate*100) / 100
		driverIncome := math.Round((actualPrice-platformFee)*100) / 100

		payment = models.Payment{
			OrderID:      int(order.ID),
			OrderNo:      order.OrderNo,
			UserID:       order.UserId,
			DriverID:     order.DriverId,
			TotalAmount:  actualPrice,
			PayAmount:    0,
			PayStatus:    PayStatusPending,
			PlatformFee:  platformFee,
			DriverIncome: driverIncome,
		}
		if err = config.DB.Create(&payment).Error; err != nil {
			return "", fmt.Errorf("创建支付记录失败: %w", err)
		}
	}

	// 4. 实际支付金额（取自实际价格或订单实际价格）
	payAmount := payment.TotalAmount
	if order.ActualPrice > 0 {
		payAmount = order.ActualPrice
	}

	// 5. 更新支付信息
	config.DB.Model(&payment).Updates(map[string]interface{}{
		"pay_amount": payAmount,
		"pay_type":   payType,
	})

	// 6. 调用第三方支付接口获取支付链接
	var payURL string
	switch payType {
	case PayTypeAlipay:
		payURL = pkg.Alipay(orderNo, payAmount)
		if payURL == "" {
			return "", errors.New("支付宝支付链接生成失败")
		}
	case PayTypeWechat:
		// 微信支付预留 (需要微信支付SDK)
		payURL = fmt.Sprintf("https://wx.tenpay.com/pay?order_no=%s&amount=%.2f", orderNo, payAmount)
	case PayTypeBalance:
		// 余额支付: 模拟直接扣款成功
		go b.handleDirectPaySuccess(orderNo, payAmount)
		payURL = "余额支付成功"
	default:
		return "", errors.New("不支持的支付方式")
	}

	log.Printf("[支付] 订单 %s 发起支付，方式=%d，金额=%.2f，URL=%s",
		orderNo, payType, payAmount, payURL)

	return payURL, nil
}

// ===== 3. 支付回调处理 =====

// ProcessPaymentCallback 处理支付异步回调。
//
// 接收支付宝/微信的异步通知:
//  1. 校验签名（本模拟版本简化处理）
//  2. 更新 Payment 记录: pay_status=1, trade_no
//  3. 更新 Order 记录: pay_status=2(已支付)
//
// tradeStatus 取值: "TRADE_SUCCESS" / "TRADE_FINISHED" / "TRADE_CLOSED"
func (b *PaymentBusiness) ProcessPaymentCallback(orderNo string, tradeNo string, tradeStatus string) error {
	if orderNo == "" || tradeNo == "" {
		return errors.New("回调参数不完整")
	}

	// 1. 查询 Payment 记录
	var payment models.Payment
	if err := config.DB.Where("order_no = ?", orderNo).First(&payment).Error; err != nil {
		return fmt.Errorf("支付记录不存在: %s", orderNo)
	}

	// 2. 判重: 已成功的支付不重复处理
	if payment.PayStatus == PayStatusSuccess {
		log.Printf("[支付] 订单 %s 回调已处理，跳过", orderNo)
		return nil
	}

	// 3. 解析交易状态
	newPayStatus := PayStatusFailed
	orderPayStatus := OrderPayPending
	switch strings.ToUpper(tradeStatus) {
	case "TRADE_SUCCESS", "TRADE_FINISHED":
		newPayStatus = PayStatusSuccess
		orderPayStatus = OrderPayPaid
	case "TRADE_CLOSED":
		newPayStatus = PayStatusFailed
		orderPayStatus = OrderPayCancel
	default:
		return fmt.Errorf("未知的交易状态: %s", tradeStatus)
	}

	// 4. 事务更新
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		// 4a. 更新 Payment
		if err := tx.Model(&payment).Updates(map[string]interface{}{
			"trade_no":   tradeNo,
			"pay_status": newPayStatus,
			"pay_amount": payment.TotalAmount,
		}).Error; err != nil {
			return err
		}

		// 4b. 更新 Order
		if err := tx.Model(&models.Order{}).
			Where("order_no = ?", orderNo).
			Update("pay_status", orderPayStatus).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("支付回调处理失败: %w", err)
	}

	log.Printf("[支付] 订单 %s 回调处理完成: tradeNo=%s, status=%s",
		orderNo, tradeNo, tradeStatus)

	return nil
}

// ===== 4. 查询支付详情 =====

// GetPaymentDetail 查询订单的支付详情。
func (b *PaymentBusiness) GetPaymentDetail(orderNo string) (*models.Payment, error) {
	var payment models.Payment
	if err := config.DB.Where("order_no = ?", orderNo).First(&payment).Error; err != nil {
		return nil, fmt.Errorf("支付记录不存在: %s", orderNo)
	}
	return &payment, nil
}

// ===== 5. 订单完成直接支付（余额/免密支付场景） =====

// CompleteAndPay 模拟高德打车"行程结束自动扣款"流程。
//
// 某些场景下（如免密支付/余额支付），行程结束直接完成扣款:
//
//	CompleteOrder + InitiatePayment(Balance) 的合并原子操作
func (b *PaymentBusiness) CompleteAndPay(ctx context.Context, orderNo string, actualMeters int32, actualSeconds int32) (*models.Payment, error) {
	// 先完成订单
	payment, err := b.CompleteOrder(ctx, orderNo, actualMeters, actualSeconds)
	if err != nil {
		return nil, err
	}

	// 自动发起余额支付（模拟免密扣款成功）
	go b.handleDirectPaySuccess(orderNo, payment.TotalAmount)

	return payment, nil
}

// ===== 内部辅助方法 =====

// handleDirectPaySuccess 模拟直接支付成功（余额/免密场景）。
func (b *PaymentBusiness) handleDirectPaySuccess(orderNo string, amount float64) {
	now := time.Now().Unix()
	tradeNo := "TRADE" + strconv.FormatInt(now, 10) + orderNo[len(orderNo)-6:]

	_ = config.DB.Transaction(func(tx *gorm.DB) error {
		// 更新 Payment
		tx.Model(&models.Payment{}).
			Where("order_no = ?", orderNo).
			Updates(map[string]interface{}{
				"pay_status": PayStatusSuccess,
				"pay_amount": amount,
				"trade_no":   tradeNo,
			})
		// 更新 Order
		tx.Model(&models.Order{}).
			Where("order_no = ?", orderNo).
			Update("pay_status", OrderPayPaid)

		return nil
	})

	log.Printf("[支付] 订单 %s 自动扣款成功: tradeNo=%s, amount=%.2f", orderNo, tradeNo, amount)
}

// ===== 计价工具函数 =====

// CalcActualFare 计算实际打车费用。
//
// 计价规则（模拟高德打车）:
//
//	总价 = 起步价(10元/3km)
//	     + 里程费(超出部分: 普通车2元/km, 专车3.5元/km)
//	     + 时长费(0.5元/分钟, 拥堵时段)
//	     + 夜间附加费(23:00-06:00 加价30%)
//	     + 过路费(实报实销)
//
//	最低消费: 12元
//
// 参数:
//   - distanceKM: 行驶里程(公里)
//   - durationMin: 行驶时长(分钟)
//   - isPremium: 是否专车
//   - tollFee: 过路费
//
// 返回: 最终价格(保留2位小数)
func CalcActualFare(distanceKM, durationMin float64, isPremium bool, tollFee float64) float64 {
	return calcActualFare(distanceKM, durationMin, isPremium, tollFee, time.Now().Hour())
}

// calcActualFare 内部计价函数，接受 hour 参数避免重复调用 time.Now()
func calcActualFare(distanceKM, durationMin float64, isPremium bool, tollFee float64, hour int) float64 {
	// 1. 基础费：起步价
	total := BasePrice

	// 2. 里程费：超起步里程后计价
	if distanceKM > BaseKM {
		extraKM := distanceKM - BaseKM
		perKM := NormalFarePerKM
		if isPremium {
			perKM = PremiumFarePerKM
		}
		total += extraKM * perKM
	}

	// 3. 时长费：超过10分钟开始计算
	if durationMin > 10 {
		extraMin := durationMin - 10
		total += extraMin * DurationFeePerMin
	}

	// 4. 夜间附加费：23:00~06:00 加价30%
	if hour >= NightStartHour || hour < NightEndHour {
		total += total * NightSurchargeRate
	}

	// 5. 过路费
	total += tollFee

	// 6. 最低消费
	if total < MinPrice {
		total = MinPrice
	}

	// 7. 保留2位小数
	return math.Round(total*100) / 100
}

// GetFareBreakdown 获取费用明细，用于前端展示。
type FareBreakdown struct {
	BaseFee      float64 `json:"base_fee"`      // 起步价
	MileageFee   float64 `json:"mileage_fee"`   // 里程费
	DurationFee  float64 `json:"duration_fee"`  // 时长费
	NightFee     float64 `json:"night_fee"`     // 夜间附加费
	TollFee      float64 `json:"toll_fee"`      // 过路费
	Total        float64 `json:"total"`         // 合计
	PlatformFee  float64 `json:"platform_fee"`  // 平台抽成
	DriverIncome float64 `json:"driver_income"` // 司机收入
}

// CalcFareBreakdown 计算费用明细。
func CalcFareBreakdown(distanceKM, durationMin float64, isPremium bool, tollFee float64) *FareBreakdown {
	return calcFareBreakdown(distanceKM, durationMin, isPremium, tollFee, time.Now().Hour())
}

// calcFareBreakdown 内部费用明细计算，接受 hour 参数避免重复调用 time.Now()
func calcFareBreakdown(distanceKM, durationMin float64, isPremium bool, tollFee float64, hour int) *FareBreakdown {
	// 起步价
	baseFee := BasePrice

	// 里程费
	var mileageFee float64
	if distanceKM > BaseKM {
		perKM := NormalFarePerKM
		if isPremium {
			perKM = PremiumFarePerKM
		}
		mileageFee = (distanceKM - BaseKM) * perKM
	}

	// 时长费
	var durationFee float64
	if durationMin > 10 {
		durationFee = (durationMin - 10) * DurationFeePerMin
	}

	// 夜间附加费
	var nightFee float64
	if hour >= NightStartHour || hour < NightEndHour {
		nightFee = (baseFee + mileageFee + durationFee) * NightSurchargeRate
	}

	// 合计
	total := baseFee + mileageFee + durationFee + nightFee + tollFee
	if total < MinPrice {
		total = MinPrice
	}
	total = math.Round(total*100) / 100

	// 平台抽成
	platformFee := math.Round(total*PlatformFeeRate*100) / 100
	driverIncome := math.Round((total-platformFee)*100) / 100

	return &FareBreakdown{
		BaseFee:      baseFee,
		MileageFee:   math.Round(mileageFee*100) / 100,
		DurationFee:  math.Round(durationFee*100) / 100,
		NightFee:     math.Round(nightFee*100) / 100,
		TollFee:      tollFee,
		Total:        total,
		PlatformFee:  platformFee,
		DriverIncome: driverIncome,
	}
}

// ===== proto响应辅助函数 =====

// PaymentToProto 将 Payment 模型转为 proto 通用返回格式。
func PaymentToProto(p *models.Payment) map[string]string {
	return map[string]string{
		"order_no":      p.OrderNo,
		"total_amount":  fmt.Sprintf("%.2f", p.TotalAmount),
		"pay_amount":    fmt.Sprintf("%.2f", p.PayAmount),
		"pay_status":    fmt.Sprintf("%d", p.PayStatus),
		"pay_type":      fmt.Sprintf("%d", p.PayType),
		"trade_no":      p.TradeNo,
		"platform_fee":  fmt.Sprintf("%.2f", p.PlatformFee),
		"driver_income": fmt.Sprintf("%.2f", p.DriverIncome),
	}
}
