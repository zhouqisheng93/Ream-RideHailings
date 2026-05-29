package service

import (
	"context"
	"errors"

	"taxi25k/common/config"
	"taxi25k/common/models"

	pbo "taxi25k/common/proto/order"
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
