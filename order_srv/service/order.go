package service

import (
	"context"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"log"
	"strconv"
	"taxi25k/common/config"
	"taxi25k/common/models"
	"taxi25k/common/pkg"
	pbs "taxi25k/common/proto/map"

	"time"

	pbo "taxi25k/common/proto/order"
)

// 定义空接口
type Service struct {
	pbo.UnimplementedOrderServer
	Amap      *pkg.AmapClient // 高德地图客户端
	mapClient pbs.MapClient   // map-srv gRPC 客户端
}

// NewService 构造函数：注入 amap 和 mapClient
func NewService(amap *pkg.AmapClient, mapClient pbs.MapClient) *Service {
	return &Service{
		Amap:      amap,
		mapClient: mapClient,
	}
}

// OrderPassengerAdd 乘客下单
func (s *Service) OrderPassengerAdd(ctx context.Context, r *pbo.OrderPassengerAddReq) (*pbo.OrderPassengerAddResp, error) {
	/*
		程序员:孙瑶瑶
		时间:5-25
		乘客下单接口：校验请求参数、生成订单号、计算预估价格、开启事务创建订单
	*/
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

// EstimatePrice 预估价格
func (s *Service) EstimatePrice(ctx context.Context, r *pbo.EstimatePriceReq) (*pbo.EstimatePriceResp, error) {

	// 这里省略实际价格计算逻辑，直接返回示例价格
	price := 18.50
	return &pbo.EstimatePriceResp{
		Price: price,
	}, nil
}

// CreateOrder 创建订单
func (s *Service) CreateOrder(ctx context.Context, r *pbo.CreateOrderReq) (*pbo.CreateOrderResp, error) {
	if s.mapClient == nil {
		return nil, errors.New("mapClient 未初始化")
	}
	if s.Amap == nil {
		return nil, errors.New("amap 客户端未初始化")
	}
	// 1. 参数校验
	if r.UserId == 0 || r.StartAddress == "" || r.EndAddress == "" {
		return nil, errors.New("参数不全：userId、起点、终点不能为空")
	}

	// 2. 起点地址转经纬度（调用高德）
	startLng, startLat, err := s.Amap.GeoCode(r.StartAddress, "")
	if err != nil {
		log.Printf("起点地址解析失败：%v", err)
		return nil, fmt.Errorf("起点地址解析失败：%w", err)
	}

	// 3. 终点地址转经纬度（调用高德）
	endLng, endLat, err := s.Amap.GeoCode(r.EndAddress, "")
	if err != nil {
		log.Printf("终点地址解析失败：%v", err)
		return nil, fmt.Errorf("终点地址解析失败：%w", err)
	}

	// 4. 调用 map-srv 路线规划，获取距离/时长
	routeResp, err := s.mapClient.RoutePlan(ctx, &pbs.RoutePlanReq{
		Origin:      fmt.Sprintf("%f,%f", startLng, startLat),
		Destination: fmt.Sprintf("%f,%f", endLng, endLat),
	})
	if err != nil {
		log.Printf("路线规划失败：%v", err)
		return nil, fmt.Errorf("路线规划失败：%w", err)
	}

	distanceKM := float64(routeResp.Distance) / 1000.0 // 米转公里
	durationMin := float64(routeResp.Duration) / 60.0  // 秒转分钟
	// 5. 计价（调用封装好的函数）
	cfg := pkg.FareConfig{
		BasePrice: 10.0, // 起步价10元
		BaseKM:    3.0,  // 前3公里
		PerKM:     2.0,  // 每公里2元
		MinPrice:  12.0, // 最低12元
	}
	price := pkg.CalcFare(distanceKM, cfg)

	// 6. 生成订单号（时间戳+随机数）
	orderNo := fmt.Sprintf("ORD%d%06d", time.Now().UnixNano(), 100000+time.Now().UnixNano()%900000)

	data := models.Order{
		OrderNo:       orderNo,
		UserId:        int(r.UserId),
		StatusAddress: r.StartAddress,
		StartLng:      startLng,
		StartLat:      startLat,
		EngLng:        endLng,
		EngLat:        endLat,
		Distance:      int(distanceKM),
		Duration:      int(durationMin),
		EstimatePrice: price,
		OrderStatus:   1, // 1=待接单

	}
	err = data.CreateOrder(config.DB)
	if err != nil {
		log.Printf("订单入库失败：%v", err)
		return nil, fmt.Errorf("订单创建失败：%w", err)
	}
	// 8. 返回结果
	return &pbo.CreateOrderResp{
		OrderNo:  orderNo,
		Distance: float32(distanceKM),
		Duration: float32(durationMin),
		Price:    float32(price),
		Status:   1,
	}, nil
}

// GetOngoingOrders 获取进行中订单
func (s *Service) GetOngoingOrders(ctx context.Context, r *pbo.GetOngoingOrdersReq) (*pbo.GetOngoingOrdersResp, error) {
	/*
		程序员:孙瑶瑶
		时间:5-25
		获取进行中订单的接口:根据用户id+订单状态查询
	*/
	var list []models.Order
	err := config.DB.Where("user_id = ? AND order_status IN (1,2)", r.UserId).Find(&list).Error
	if err != nil {
		return nil, errors.New("查询进行中订单失败")
	}

	var orders []*pbo.OrderInfo
	for _, o := range list {
		orders = append(orders, &pbo.OrderInfo{
			Id:            int64(o.ID),
			OrderNo:       o.OrderNo,
			UserId:        int64(o.UserId),
			CarId:         int64(o.CarId),
			StartAddress:  o.StatusAddress,
			StartLng:      o.StartLng,
			StartLat:      o.StartLat,
			EstimatePrice: o.EstimatePrice,
			ActualPrice:   o.ActualPrice,
			OrderStatus:   int32(o.OrderStatus),
			PayStatus:     int32(o.PayStatus),
			CreatedAt:     o.CreatedAt.Format(time.RFC3339),
		})
	}

	return &pbo.GetOngoingOrdersResp{
		Orders: orders,
	}, nil
}

// CancelOrder 乘客取消订单
func (s *Service) CancelOrder(ctx context.Context, r *pbo.CancelOrderReq) (*pbo.CancelOrderResp, error) {
	// 省略订单状态校验与更新逻辑
	if r.OrderNo == "" {
		return nil, errors.New("订单号不能为空")
	}

	// 示例：更新订单状态为已取消
	// ...

	return &pbo.CancelOrderResp{
		Success: true,
	}, nil
}

// GetOrderDetail 获取订单详情
func (s *Service) GetOrderDetail(ctx context.Context, r *pbo.GetOrderDetailReq) (*pbo.GetOrderDetailResp, error) {
	var order models.Order
	err := config.DB.Where("order_no = ?", r.OrderNo).First(&order).Error
	if err != nil {
		return nil, errors.New("订单不存在")
	}

	return &pbo.GetOrderDetailResp{
		Order: &pbo.OrderInfo{
			Id:            int64(order.ID),
			OrderNo:       order.OrderNo,
			UserId:        int64(order.UserId),
			CarId:         int64(order.CarId),
			StartAddress:  order.StatusAddress,
			StartLng:      order.StartLng,
			StartLat:      order.StartLat,
			EstimatePrice: order.EstimatePrice,
			ActualPrice:   order.ActualPrice,
			OrderStatus:   int32(order.OrderStatus),
			PayStatus:     int32(order.PayStatus),
			CreatedAt:     strconv.FormatInt(order.CreatedAt.Unix(), 10),
			UpdatedAt:     strconv.FormatInt(order.UpdatedAt.Unix(), 10),
		},
	}, nil
}

// GetHistoryOrders 获取历史订单列表
func (s *Service) GetHistoryOrders(ctx context.Context, r *pbo.GetHistoryOrdersReq) (*pbo.GetHistoryOrdersResp, error) {
	/*

	 */
	var list []models.Order
	var total int64

	query := config.DB.Model(&models.Order{}).Where("user_id = ? AND order_status IN (3,4)", r.UserId)
	err := query.Count(&total).Error
	if err != nil {
		return nil, errors.New("查询订单总数失败")
	}

	err = query.
		Order("created_at DESC").
		Offset(int((r.Page - 1) * r.PageSize)).
		Limit(int(r.PageSize)).
		Find(&list).Error
	if err != nil {
		return nil, errors.New("查询历史订单失败")
	}

	var orders []*pbo.OrderInfo
	for _, o := range list {
		orders = append(orders, &pbo.OrderInfo{
			Id:            int64(o.ID),
			OrderNo:       o.OrderNo,
			UserId:        int64(o.UserId),
			CarId:         int64(o.CarId),
			StartAddress:  o.StatusAddress,
			StartLng:      o.StartLng,
			StartLat:      o.StartLat,
			EstimatePrice: o.EstimatePrice,
			ActualPrice:   o.ActualPrice,
			OrderStatus:   int32(o.OrderStatus),
			PayStatus:     int32(o.PayStatus),
			CreatedAt:     o.CreatedAt.Format(time.RFC3339),
		})
	}

	return &pbo.GetHistoryOrdersResp{
		Orders: orders,
		Total:  total,
	}, nil
}

// InitiatePayment 发起支付
func (s *Service) InitiatePayment(ctx context.Context, r *pbo.InitiatePaymentReq) (*pbo.InitiatePaymentResp, error) {
	var order models.Order
	err := config.DB.Where("order_no = ? AND user_id = ?", r.OrderNo, r.UserId).First(&order).Error
	if err != nil {
		return nil, errors.New("订单不存在")
	}
	if order.PayStatus != 1 {
		return nil, errors.New("订单状态不支持支付")
	}
	total := 9.9
	// 示例：调用第三方支付接口获取支付链接
	payUrl := pkg.Alipay(order.OrderNo, total)

	return &pbo.InitiatePaymentResp{
		PayUrl: payUrl,
	}, nil
}

// TripPublish 顺风车行程发布（整合地址解析）
func (s *Service) TripPublish(ctx context.Context, req *pbo.TripPublishRequest) (*pbo.CommonResponse, error) {
	// 1. 解析起点地址为经纬度
	startLng, startLat, err := s.Amap.GeoCode(req.StartPoint.Desc, "")
	fmt.Println(startLng, startLat, err)
	if err != nil {
		return &pbo.CommonResponse{Code: 400, Msg: "起点地址解析失败"}, nil
	}

	// 2. 解析终点地址为经纬度（这里的err已经声明过，不能再用 :=）
	endLng, endLat, err := s.Amap.GeoCode(req.EndPoint.Desc, "")
	fmt.Println(endLng, endLat)
	if err != nil {
		return &pbo.CommonResponse{Code: 400, Msg: "终点地址解析失败"}, nil
	}

	// 3. 生成订单号（修正 fmt.Sprintf 语法）
	orderNo := fmt.Sprintf("TRIP%d", time.Now().Unix())

	// 4. 保存订单到数据库（字段和你的 GORM 结构体完全对齐）
	order := &models.Order{
		OrderNo:       orderNo,
		UserId:        int(req.UserId),
		StatusAddress: req.StartPoint.Desc,
		StartLng:      startLng,
		StartLat:      startLat,
		OrderStatus:   1, // 待接单
		PayStatus:     1, // 待支付
		EngLat:        endLat,
		EngLng:        endLng,
	}

	if err := config.DB.Create(order).Error; err != nil {
		return &pbo.CommonResponse{Code: 500, Msg: "订单创建失败"}, nil
	}

	return &pbo.CommonResponse{
		Code: 0,
		Msg:  "行程发布成功",
		Data: map[string]string{
			"order_no": orderNo,
		},
	}, nil
}
