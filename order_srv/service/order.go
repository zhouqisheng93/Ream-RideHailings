package service

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"log"
	"strconv"
	"taxi25k/common/config"
	"taxi25k/common/models"
	"taxi25k/common/pkg"

	pbo "taxi25k/common/proto/order"
)

// 定义空接口
type Service struct {
	pbo.UnimplementedOrderServer
}

// 实现方法
func (s *Service) OrderPassengerAdd(ctx context.Context, r *pbo.OrderPassengerAddReq) (*pbo.OrderPassengerAddResp, error) {

	if r.UserId <= 0 {
		return nil, errors.New("用户ID不合法")
	}
	if r.StatusAddress == "" {
		return nil, errors.New("出发地不能为空")
	}
	if r.StartLng < -180 || r.StartLng > 180 || r.StartLat < -90 || r.StartLat > 90 {
		return nil, errors.New("经纬度不合法")
	}
	if r.Distance <= 0 || r.Duration <= 0 {
		return nil, errors.New("里程或时长不合法")
	}

	orderNo := pkg.Snow()
	if orderNo == 0 {
		return nil, errors.New("订单号生成失败")
	}

	estimatePrice := float64(r.Distance) * 2.5
	order := models.Order{
		OrderNo:       strconv.FormatInt(orderNo, 10),
		UserId:        int(r.UserId),
		StatusAddress: r.StatusAddress,
		StartLng:      float64(r.StartLng),
		StartLat:      float64(r.StartLat),
		Distance:      int(r.Distance),
		Duration:      int(r.Duration),
		EstimatePrice: estimatePrice,
		OrderStatus:   1,
		PayStatus:     1,
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		// 用事务对象 tx 操作数据库
		return order.CreateOrder(tx)
	})
	if err != nil {
		log.Printf("订单事务提交失败：orderNo=%v, err=%v", orderNo, err)
		return nil, errors.New("订单添加失败，请稍后重试")
	}

	log.Printf("乘客下单成功：orderNo=%v, userId=%d", orderNo, order.UserId)

	return &pbo.OrderPassengerAddResp{
		Msg:           "乘客下单成功",
		OrderNo:       strconv.FormatInt(orderNo, 10),
		OrderStatus:   1,
		EstimatePrice: float32(estimatePrice),
	}, nil
}
