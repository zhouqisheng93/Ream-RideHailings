package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"
	rabiitmq "taxi25k/RabbitMQ"
	"taxi25k/RabbitMQ/RabbitMQ"
	"taxi25k/common/config"
	"taxi25k/common/models"
	"taxi25k/common/pkg"
	"taxi25k/common/pkg/consts"
	pbs "taxi25k/common/proto/map"
	"taxi25k/order_srv/dao"

	"gorm.io/gorm"

	"time"

	pbo "taxi25k/common/proto/order"
)

// 定义空接口
type Service struct {
	pbo.UnimplementedOrderServer
	Amap      *pkg.AmapClient  // 高德地图客户端
	mapClient pbs.MapClient    // map-srv gRPC 客户端
	Pay       *PaymentBusiness // 支付业务层
}

// NewService 构造函数：注入 amap 和 mapClient
func NewService(amap *pkg.AmapClient, mapClient pbs.MapClient) *Service {
	return &Service{
		Amap:      amap,
		mapClient: mapClient,
		Pay:       NewPaymentBusiness(),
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

	var discount float64

	if r.Type == 1 {
		var couponRecord models.CouponRecord
		if err := couponRecord.CouponRecordFind(config.DB, r.UserId); err != nil {
			return nil, fmt.Errorf("用户优惠券查询失败: %v", err)
		}

		var timeLocation models.TimeLocation
		if err := timeLocation.FirstTimeLocation(config.DB, couponRecord.TimeLocationID); err != nil {
			return nil, fmt.Errorf("优惠券规则查询失败: %v", err)
		}

		if len(timeLocation.TimeLocationRule.Cities) > 0 &&
			timeLocation.TimeLocationRule.Cities[0] == "全国" {
			discount = timeLocation.Value
			couponRecord.Status = 2
			if err := couponRecord.UpdateStatus(config.DB); err != nil {
				return nil, fmt.Errorf("优惠券状态修改失败: %v", err)
			}
		} else {
			city := pkg.ReverseGeocoding(r.StatusAddress)

			matched := false
			for _, c := range timeLocation.TimeLocationRule.Cities {
				if strings.Contains(city, c) || strings.Contains(c, city) {
					discount = timeLocation.Value
					couponRecord.Status = 2
					if err := couponRecord.UpdateStatus(config.DB); err != nil {
						return nil, fmt.Errorf("优惠券状态修改失败: %v", err)
					}
					matched = true
					break
				}
			}

			if !matched {
				// 地址不在可用城市范围内，明确处理
				return nil, fmt.Errorf("当前地址(%s)不在优惠券适用范围内", city)
			}
		}
	}

	estimatePrice := float64(r.Distance) * 2.5
	estimatePrice -= discount

	fareCfg := pkg.FareConfig{
		BasePrice: 10.0, // 起步价10元
		BaseKM:    3.0,  // 前3公里
		PerKM:     2.0,  // 每公里2元
		MinPrice:  12.0, // 最低12元
	}
	estimatePrice = pkg.CalcFare(float64(r.Distance), fareCfg)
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

	orderCart := models.OrderCartDate{
		OrderNo:       strconv.FormatInt(orderNo, 10),
		UserId:        int(r.UserId),
		StatusAddress: r.StatusAddress,
		StartLng:      float64(r.StartLng),
		StartLat:      float64(r.StartLat),
		EstimatePrice: estimatePrice,
	}
	jsonDate, _ := json.Marshal(orderCart)
	rabbitmq := rabiitmq.NewRabbitMQSimple(RabbitMQ.OrderPassengerAdd)
	rabbitmq.PublishSimple(string(jsonDate))
	fmt.Println("发送成功！")

	return &pbo.OrderPassengerAddResp{
		Msg:           "乘客下单成功",
		OrderNo:       strconv.FormatInt(orderNo, 10),
		OrderStatus:   1,
		EstimatePrice: float32(estimatePrice),
	}, nil
}

// EstimatePrice 预估价格业务
// Tags EstimatePrice
// @summary 预估订单价格
// @parameter 预估价格请求参数（包含出发地、目的地、里程等）
// @produce 预估价格响应（预估金额）
// @return error 业务错误信息（价格计算失败）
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

// GetOngoingOrders 获取进行中订单业务
// Tags GetOngoingOrders
// @summary 获取用户进行中的订单列表
// @parameter 获取进行中订单请求参数（包含用户ID）
// @produce 进行中订单列表响应（订单信息数组）
// @return error 业务错误信息（查询进行中订单失败/参数不合法）
func (s *Service) GetOngoingOrders(ctx context.Context, r *pbo.GetOngoingOrdersReq) (*pbo.GetOngoingOrdersResp, error) {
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
			DriverId:      int64(o.DriverId),
			StartAddress:  o.StatusAddress,
			EndAddress:    o.EndAddress,
			StartLng:      o.StartLng,
			StartLat:      o.StartLat,
			EndLng:        strconv.FormatFloat(o.EngLng, 'f', 6, 64),
			EndLat:        strconv.FormatFloat(o.EngLat, 'f', 6, 64),
			Distance:      int32(o.Distance),
			Duration:      int32(o.Duration),
			Source:        int32(o.Source),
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

// GetOrderDetail 获取订单详情业务
// Tags GetOrderDetail
// @summary 根据订单号查询订单详细信息（含乘客信息脱敏、费用明细、状态变更记录）
// @parameter 获取订单详情请求参数（包含订单号）
// @produce 订单详情响应（完整订单信息 + 乘客信息 + 费用明细 + 状态变更时间线）
// @return error 业务错误信息（订单不存在/订单号为空/查询失败）
func (s *Service) GetOrderDetail(ctx context.Context, r *pbo.GetOrderDetailReq) (*pbo.GetOrderDetailResp, error) {
	var order models.Order
	err := config.DB.Where("order_no = ?", r.OrderNo).First(&order).Error
	if err != nil {
		return nil, errors.New("订单不存在")
	}

	resp := &pbo.GetOrderDetailResp{
		Order: &pbo.OrderInfo{
			Id:            int64(order.ID),
			OrderNo:       order.OrderNo,
			UserId:        int64(order.UserId),
			CarId:         int64(order.CarId),
			StartAddress:  order.StatusAddress,
			StartLng:      order.StartLng,
			StartLat:      order.StartLat,
			EndAddress:    order.EndAddress,
			EndLng:        strconv.FormatFloat(order.EngLng, 'f', 6, 64),
			EndLat:        strconv.FormatFloat(order.EngLat, 'f', 6, 64),
			EstimatePrice: order.EstimatePrice,
			ActualPrice:   order.ActualPrice,
			OrderStatus:   int32(order.OrderStatus),
			PayStatus:     int32(order.PayStatus),
			Distance:      int32(order.Distance),
			Duration:      int32(order.Duration),
			DriverId:      int64(order.DriverId),
			Source:        int32(order.Source),
			CreatedAt:     strconv.FormatInt(order.CreatedAt.Unix(), 10),
			UpdatedAt:     strconv.FormatInt(order.UpdatedAt.Unix(), 10),
		},
	}

	// === 1. 乘客信息（脱敏） ===
	if order.UserId > 0 {
		var user models.User
		if err := config.DB.Where("id = ?", order.UserId).First(&user).Error; err == nil {
			resp.Passenger = &pbo.PassengerInfo{
				UserId:   int64(user.ID),
				NickName: user.NickName,
				RealName: pkg.MaskRealName(user.IsName),
				Phone:    pkg.MaskPhone(user.Phone),
				Avatar:   user.Avatar,
			}
		} else {
			log.Printf("[GetOrderDetail] 查询乘客信息失败: userId=%d, err=%v", order.UserId, err)
		}
	}

	// === 2. 费用明细（仅已完结订单展示） ===
	if order.OrderStatus == models.OrderStatusFinished || order.ActualPrice > 0 {
		distanceKM := float64(order.Distance) / 1000.0
		durationMin := float64(order.Duration) / 60.0
		breakdown := CalcFareBreakdown(distanceKM, durationMin, false, 0)
		resp.FareBreakdown = &pbo.FareBreakdownInfo{
			BaseFee:      breakdown.BaseFee,
			MileageFee:   breakdown.MileageFee,
			DurationFee:  breakdown.DurationFee,
			NightFee:     breakdown.NightFee,
			TollFee:      breakdown.TollFee,
			Total:        breakdown.Total,
			PlatformFee:  breakdown.PlatformFee,
			DriverIncome: breakdown.DriverIncome,
		}
	}

	// === 3. 状态变更记录（从审计日志 + 改派记录中提取） ===
	var idempotencyLogs []models.IdempotencyLog
	config.DB.Where("order_no = ?", r.OrderNo).Order("created_at ASC").Find(&idempotencyLogs)

	var reDispatchRecords []models.ReDispatchRecord
	config.DB.Where("order_no = ?", r.OrderNo).Order("created_at ASC").Find(&reDispatchRecords)

	// 合并状态变更时间线
	type statusEntry struct {
		createdAt time.Time
		log       *pbo.StatusChangeLog
	}
	var entries []statusEntry

	// 从幂等审计日志提取
	for _, logEntry := range idempotencyLogs {
		entries = append(entries, statusEntry{
			createdAt: logEntry.CreatedAt,
			log: &pbo.StatusChangeLog{
				Action:     logEntry.Action,
				ActionDesc: getActionDesc(logEntry.Action),
				PrevStatus: int32(logEntry.PrevStatus),
				NewStatus:  int32(logEntry.NewStatus),
				Reason:     int32(logEntry.Reason),
				Remark:     logEntry.Remark,
				CreatedAt:  logEntry.CreatedAt.Format(time.RFC3339),
			},
		})
	}

	// 从改派记录提取
	for _, rd := range reDispatchRecords {
		reasonStr := ""
		switch rd.Reason {
		case 1:
			reasonStr = "司机拒单"
		case 2:
			reasonStr = "司机超时未接"
		case 3:
			reasonStr = "乘客要求改派"
		case 4:
			reasonStr = "系统调度"
		}
		entries = append(entries, statusEntry{
			createdAt: rd.CreatedAt,
			log: &pbo.StatusChangeLog{
				Action:     "redispatch_order",
				ActionDesc: fmt.Sprintf("订单改派(第%d轮: %s)", rd.Round, reasonStr),
				PrevStatus: int32(rd.StatusBefore),
				NewStatus:  int32(rd.StatusAfter),
				Reason:     int32(rd.Reason),
				Remark:     rd.Remark,
				CreatedAt:  rd.CreatedAt.Format(time.RFC3339),
			},
		})
	}

	// 按时间排序
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].createdAt.Before(entries[j].createdAt)
	})

	for _, e := range entries {
		resp.StatusLog = append(resp.StatusLog, e.log)
	}

	return resp, nil
}

// getActionDesc 操作类型转中文描述
func getActionDesc(action string) string {
	switch action {
	case "cancel_order":
		return "取消订单"
	case "redispatch_order":
		return "订单改派"
	case "accept_by_driver":
		return "司机接单"
	case "complete_order":
		return "行程完成"
	case "create_order":
		return "创建订单"
	default:
		return action
	}
}

// GetHistoryOrders 获取历史订单列表业务
// Tags GetHistoryOrders
// @summary 分页查询用户历史订单列表（已完结/已取消订单）
// @parameter 获取历史订单请求参数（包含用户ID、页码、每页数量）
// @produce 历史订单列表响应（订单信息数组、总记录数）
// @return error 业务错误信息（查询订单总数失败/查询历史订单失败/参数不合法）
func (s *Service) GetHistoryOrders(ctx context.Context, r *pbo.GetHistoryOrdersReq) (*pbo.GetHistoryOrdersResp, error) {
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
			DriverId:      int64(o.DriverId),
			StartAddress:  o.StatusAddress,
			EndAddress:    o.EndAddress,
			StartLng:      o.StartLng,
			StartLat:      o.StartLat,
			EndLng:        strconv.FormatFloat(o.EngLng, 'f', 6, 64),
			EndLat:        strconv.FormatFloat(o.EngLat, 'f', 6, 64),
			Distance:      int32(o.Distance),
			Duration:      int32(o.Duration),
			Source:        int32(o.Source),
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

// InitiatePayment 发起支付业务
// Tags InitiatePayment
// @summary 用户发起订单支付并获取支付链接
// @parameter 发起支付请求参数（包含订单号、用户ID）
// @produce 支付响应（支付链接）
// @return error 业务错误信息（订单不存在/订单状态不支持支付/支付链接生成失败）
func (s *Service) InitiatePayment(ctx context.Context, r *pbo.InitiatePaymentReq) (*pbo.InitiatePaymentResp, error) {
	// 委托给支付业务层处理（默认使用支付宝）
	payURL, err := s.Pay.InitiatePayment(ctx, r.OrderNo, int32(r.UserId), 2)
	if err != nil {
		return nil, err
	}

	return &pbo.InitiatePaymentResp{
		PayUrl: payURL,
	}, nil
}

// CompleteOrder 行程结束结算。
// 司机确认到达目的地后调用，计算实际费用、创建支付记录。
func (s *Service) CompleteOrder(ctx context.Context, r *pbo.CompleteOrderReq) (*pbo.CompleteOrderResp, error) {
	payment, err := s.Pay.CompleteOrder(ctx, r.OrderNo, r.ActualMeters, r.ActualSeconds)
	if err != nil {
		return &pbo.CompleteOrderResp{
			Code: 500,
			Msg:  err.Error(),
		}, nil
	}

	return &pbo.CompleteOrderResp{
		Code:    0,
		Msg:     "行程结算成功",
		Payment: PaymentToProto(payment),
	}, nil
}

// TripPublish 顺风车行程发布业务（整合地址解析）
// Tags TripPublish
// @summary 发布顺风车行程（解析起终点地址、创建订单）
// @parameter 行程发布请求参数（包含用户ID、起点描述、终点描述）
// @produce 行程发布响应（发布结果、订单号）
// @return error 业务错误信息（起点地址解析失败/终点地址解析失败/订单创建失败）
func (s *Service) TripPublish(ctx context.Context, req *pbo.TripPublishRequest) (*pbo.CommonResponse, error) {
	role, ok := ctx.Value("role").(int)
	if !ok || role != consts.RolePassenger {
		return nil, errors.New("只有乘客可以发布行程")
	}
	// 1. 解析起点地址为经纬度
	startLng, startLat, err := s.Amap.GeoCode(req.StartPoint.Desc, "")
	fmt.Println(startLng, startLat, err)
	if err != nil {

		return nil, errors.New("起点地址解析失败")
	}

	// 2. 解析终点地址为经纬度（这里的err已经声明过，不能再用 :=）
	endLng, endLat, err := s.Amap.GeoCode(req.EndPoint.Desc, "")
	fmt.Println(endLng, endLat)
	if err != nil {

		return nil, errors.New("终点地址解析失败")
	}

	// 3. 生成订单号（修正 fmt.Sprintf 语法）
	routeResp, err := s.mapClient.RoutePlan(ctx, &pbs.RoutePlanReq{
		Origin:      fmt.Sprintf("%f,%f", startLng, startLat),
		Destination: fmt.Sprintf("%f,%f", endLng, endLat),
	})
	if err != nil {
		log.Printf("路线规划失败：%v", err)
		return nil, fmt.Errorf("路线规划失败：%w", err)
	}
	orderNo := fmt.Sprintf("TRIP%d", time.Now().Unix())
	// 4. 计价：算预估价格
	distanceKM := float64(routeResp.Distance) / 1000.0 // 米转公里
	durationMin := float64(routeResp.Duration) / 60.0  // 秒转分钟
	// 5. 计价（调用封装好的函数）
	fareCfg := pkg.FareConfig{
		BasePrice: 10.0, // 起步价10元
		BaseKM:    3.0,  // 前3公里
		PerKM:     2.0,  // 每公里2元
		MinPrice:  12.0, // 最低12元
	}
	estimatedPrice := pkg.CalcFare(distanceKM, fareCfg)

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
		Distance:      int(distanceKM),
		Duration:      int(durationMin),
		EstimatePrice: estimatedPrice,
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

// 后台财务管理
func (s *Service) FinancialControl(ctx context.Context, r *pbo.FinancialControlReq) (*pbo.FinancialControlResp, error) {
	findOrder := models.Order{}
	list := findOrder.FindOrder(config.DB, r)
	plist := []*pbo.FinancialControlData{}
	fmt.Println(list)
	for _, v := range list {
		pone := pbo.FinancialControlData{
			OrderNo:       v.OrderNo,
			UserId:        int64(v.UserId),
			DriverId:      int64(v.DriverId),
			CarId:         int64(v.CarId),
			StatusAddress: v.StatusAddress,
			EndAddress:    v.EndAddress,
			Distance:      int64(v.Distance),
			Duration:      int64(v.Duration),
			EstimatePrice: float32(v.EstimatePrice),
			ActualPrice:   float32(v.ActualPrice),
			OrderStatus:   int64(v.OrderStatus),
			PayStatus:     int64(v.PayStatus),
		}
		plist = append(plist, &pone)
	}
	return &pbo.FinancialControlResp{
		List: plist,
	}, nil
}

// 查询订单详细
func (s *Service) OrderDetails(ctx context.Context, r *pbo.OrderDetailsReq) (*pbo.OrderDetailsResp, error) {
	findOrderDetails := models.Order{}
	err := findOrderDetails.FindOrderDetails(config.DB, r.OrderNo)
	if err != nil {
		return nil, errors.New("订单详细查询失败")
	}
	return &pbo.OrderDetailsResp{
		OrderNo:       findOrderDetails.OrderNo,
		UserId:        int64(findOrderDetails.UserId),
		DriverId:      int64(findOrderDetails.DriverId),
		CarId:         int64(findOrderDetails.CarId),
		StatusAddress: findOrderDetails.StatusAddress,
		EndAddress:    findOrderDetails.EndAddress,
		Distance:      int64(findOrderDetails.Distance),
		Duration:      int64(findOrderDetails.Duration),
		EstimatePrice: float32(findOrderDetails.EstimatePrice),
		ActualPrice:   float32(findOrderDetails.ActualPrice),
		OrderStatus:   int64(findOrderDetails.OrderStatus),
		PayStatus:     int64(findOrderDetails.PayStatus),
	}, nil
}

// CreateComment 创建评价（支持乘客评价司机 / 司机评价乘客双向）
// yxy 6-1
func (s *Service) CreateComment(ctx context.Context, req *pbo.CreateCommentReq) (*pbo.CreateCommentResp, error) {
	if req.OrderId <= 0 && req.OrderNo == "" {
		return &pbo.CreateCommentResp{Code: 500, Msg: "订单信息不能为空"}, nil
	}
	if req.Role != 1 && req.Role != 2 {
		return &pbo.CreateCommentResp{Code: 500, Msg: "评价角色无效（1-乘客评价司机, 2-司机评价乘客）"}, nil
	}
	if req.Score < 1 || req.Score > 5 {
		return &pbo.CreateCommentResp{Code: 500, Msg: "评分必须在1-5之间"}, nil
	}

	// 校验订单存在且已完成
	var order models.Order
	tx := config.DB.Model(&models.Order{})
	if req.OrderId > 0 {
		tx = tx.Where("id = ?", req.OrderId)
	} else {
		tx = tx.Where("order_no = ?", req.OrderNo)
	}
	if err := tx.First(&order).Error; err != nil {
		return &pbo.CreateCommentResp{Code: 500, Msg: "订单不存在"}, nil
	}
	if order.OrderStatus != models.OrderStatusFinished {
		return &pbo.CreateCommentResp{Code: 500, Msg: "仅已完成订单可以评价"}, nil
	}

	// 保存评价
	comment := &models.Comment{
		OrderID:  int(req.OrderId),
		OrderNo:  req.OrderNo,
		UserID:   int(req.UserId),
		DriverID: int(req.DriverId),
		Role:     int(req.Role),
		Score:    int(req.Score),
		Content:  req.Content,
		Tags:     req.Tags,
		Status:   1,
	}
	if err := config.DB.Create(comment).Error; err != nil {
		return &pbo.CreateCommentResp{Code: 500, Msg: "评价提交失败: " + err.Error()}, nil
	}

	// 如果是乘客评价司机（role=1），更新司机的平均评分
	if req.Role == 1 {
		var avg float64
		config.DB.Model(&models.Comment{}).
			Select("COALESCE(AVG(score), 0)").
			Where("driver_id = ? AND role = 1", req.DriverId).
			Scan(&avg)
		config.DB.Model(&models.Driver{}).
			Where("id = ?", req.DriverId).
			Update("score", avg)
	}

	return &pbo.CreateCommentResp{
		Code:      200,
		Msg:       "评价提交成功",
		CommentId: int64(comment.ID),
	}, nil
}

// GetComments 查询评价列表
// yxy 6-1
func (s *Service) GetComments(ctx context.Context, req *pbo.GetCommentsReq) (*pbo.GetCommentsResp, error) {
	var list []models.Comment
	tx := config.DB.Model(&models.Comment{}).Order("created_at DESC")
	if req.OrderId > 0 {
		tx = tx.Where("order_id = ?", req.OrderId)
	}
	if req.DriverId > 0 {
		tx = tx.Where("driver_id = ?", req.DriverId)
	}
	if req.UserId > 0 {
		tx = tx.Where("user_id = ?", req.UserId)
	}
	if req.Role > 0 {
		tx = tx.Where("role = ?", req.Role)
	}
	if err := tx.Find(&list).Error; err != nil {
		return &pbo.GetCommentsResp{Code: 500, Msg: "查询评价失败"}, nil
	}

	var result []*pbo.CommentInfo
	for _, c := range list {
		result = append(result, &pbo.CommentInfo{
			Id:        int64(c.ID),
			OrderId:   int64(c.OrderID),
			OrderNo:   c.OrderNo,
			UserId:    int64(c.UserID),
			DriverId:  int64(c.DriverID),
			Role:      int32(c.Role),
			Score:     int32(c.Score),
			Content:   c.Content,
			Tags:      c.Tags,
			CreatedAt: c.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &pbo.GetCommentsResp{
		Code: 200,
		Msg:  "查询成功",
		List: result,
	}, nil
}

// 同一个操作重复执行 N 次，结果和只执行 1 次完全一样，不会多出数据、不会重复扣费。
// CancelOrder 乘客取消订单（带幂等键 + 取消原因枚举 + 审计记录）
// Tags CancelOrder
// @summary PUT /api/v1/orders/{order_id}/cancel — 支持幂等键防重与取消原因枚举
// @parameter 取消订单请求（order_no, user_id, idempotency_key, cancel_reason, remark）
// @produce code=200时Success=true，幂等命中或状态不符时返回对应code+msg
// @return error 业务错误信息（订单号为空/无权限/状态不允许/取消失败）
func (s *Service) CancelOrder(ctx context.Context, r *pbo.CancelOrderReq) (*pbo.CancelOrderResp, error) {
	if r.OrderNo == "" {
		return &pbo.CancelOrderResp{Success: false, Code: 400, Msg: "订单号不能为空"}, nil
	}
	if r.UserId <= 0 {
		return &pbo.CancelOrderResp{Success: false, Code: 400, Msg: "用户ID不合法"}, nil
	}
	if r.IdempotencyKey == "" {
		return &pbo.CancelOrderResp{Success: false, Code: 400, Msg: "幂等键（idempotency_key）不能为空"}, nil
	}
	// 取消原因校验：1-6
	if r.CancelReason < 1 || r.CancelReason > 6 {
		return &pbo.CancelOrderResp{Success: false, Code: 400, Msg: "取消原因无效（取值1-6）"}, nil
	}

	dao := dao.NewOrderDAO(config.DB)
	order, auditLog, err := dao.CancelOrderWithIdempotency(
		r.OrderNo,
		int32(r.UserId),
		r.IdempotencyKey,
		r.CancelReason,
		"", // remark 暂不传入
	)
	if err != nil {
		return &pbo.CancelOrderResp{
			Success: false,
			Code:    500,
			Msg:     err.Error(),
		}, nil
	}

	// 幂等命中：审计记录非本次新建
	if auditLog.ID != 0 && order.ID == 0 {
		return &pbo.CancelOrderResp{
			Success: true,
			Code:    200,
			Msg:     "订单已取消（幂等命中）",
		}, nil
	}

	log.Printf("订单取消成功：orderNo=%s, userId=%d, reason=%d, idempotencyKey=%s",
		r.OrderNo, r.UserId, r.CancelReason, r.IdempotencyKey)

	return &pbo.CancelOrderResp{
		Success: true,
		Code:    200,
		Msg:     "取消成功",
	}, nil
}

// ReDispatchOrder 订单改派（触发派单引擎重算，记录完整改派链路，事务内保证状态一致）
// Tags ReDispatchOrder
// @summary POST /api/v1/orders/{order_id}/re-dispatch — 订单改派
// @parameter 改派请求（order_no, user_id, reason, idempotency_key, remark）
// @produce 改派响应（success, code, msg, dispatch_round, old_driver_id）
// @return error 业务错误信息
func (s *Service) ReDispatchOrder(ctx context.Context, r *pbo.ReDispatchOrderReq) (*pbo.ReDispatchOrderResp, error) {
	if r.OrderNo == "" {
		return &pbo.ReDispatchOrderResp{Success: false, Code: 400, Msg: "订单号不能为空"}, nil
	}
	if r.UserId <= 0 {
		return &pbo.ReDispatchOrderResp{Success: false, Code: 400, Msg: "用户ID不合法"}, nil
	}
	if r.IdempotencyKey == "" {
		return &pbo.ReDispatchOrderResp{Success: false, Code: 400, Msg: "幂等键（idempotency_key）不能为空"}, nil
	}
	if r.Reason < 1 || r.Reason > 4 {
		return &pbo.ReDispatchOrderResp{Success: false, Code: 400, Msg: "改派原因无效（取值1-4）"}, nil
	}

	orderDAO := dao.NewOrderDAO(config.DB)
	order, dispatchRecord, auditLog, err := orderDAO.ReDispatchOrder(
		r.OrderNo,
		int32(r.UserId),
		r.Reason,
		r.IdempotencyKey,
		r.Remark,
	)
	if err != nil {
		return &pbo.ReDispatchOrderResp{
			Success: false,
			Code:    500,
			Msg:     err.Error(),
		}, nil
	}

	// 幂等命中
	if auditLog.ID != 0 && order.ID == 0 {
		return &pbo.ReDispatchOrderResp{
			Success: true,
			Code:    200,
			Msg:     "订单已改派（幂等命中）",
		}, nil
	}

	log.Printf("订单改派成功：orderNo=%s, userId=%d, reason=%d, round=%d, oldDriverId=%d, idempotencyKey=%s",
		r.OrderNo, r.UserId, r.Reason, dispatchRecord.Round, dispatchRecord.OldDriverId, r.IdempotencyKey)

	return &pbo.ReDispatchOrderResp{
		Success:        true,
		Code:           200,
		Msg:            "改派成功",
		DispatchRound:  int32(dispatchRecord.Round),
		OldDriverId:    int64(dispatchRecord.OldDriverId),
		OldOrderStatus: int32(dispatchRecord.StatusBefore),
	}, nil
}

// GetUserOrderList 用户订单历史记录
// POST /auth/order/user/list
// 用户查看个人历史出行记录，支持按订单状态筛选（0-全部 1-待接单 2-进行中 3-已完成 4-已取消）
// 返回：分页订单列表（含订单号、时间、起终点、业务类型、金额等），方便用户管理出行记录
func (s *Service) GetUserOrderList(ctx context.Context, r *pbo.GetUserOrderListReq) (*pbo.GetUserOrderListResp, error) {
	// 1. 参数校验
	if r.UserId <= 0 {
		return &pbo.GetUserOrderListResp{Code: 400, Msg: "用户ID不合法"}, nil
	}
	if r.OrderStatus < 0 || r.OrderStatus > 4 {
		return &pbo.GetUserOrderListResp{Code: 400, Msg: "订单状态无效（0-全部 1-待接单 2-进行中 3-已完成 4-已取消）"}, nil
	}

	// 2. 默认分页
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 {
		r.PageSize = 20
	}
	if r.PageSize > 100 {
		r.PageSize = 100
	}

	// 3. 构建查询
	query := config.DB.Model(&models.Order{}).Where("user_id = ?", r.UserId)

	// 按订单状态筛选：0=全部，否则按指定状态
	if r.OrderStatus > 0 {
		query = query.Where("order_status = ?", r.OrderStatus)
	}

	// 4. 查询总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Printf("查询用户订单总数失败：userId=%d, err=%v", r.UserId, err)
		return &pbo.GetUserOrderListResp{Code: 500, Msg: "查询订单总数失败"}, nil
	}

	// 5. 分页查询订单列表（按创建时间倒序）
	var list []models.Order
	err := query.
		Order("created_at DESC").
		Offset(int((r.Page - 1) * r.PageSize)).
		Limit(int(r.PageSize)).
		Find(&list).Error
	if err != nil {
		log.Printf("查询用户订单列表失败：userId=%d, err=%v", r.UserId, err)
		return &pbo.GetUserOrderListResp{Code: 500, Msg: "查询订单列表失败"}, nil
	}

	// 6. 转换为 proto 结构
	var orders []*pbo.OrderInfo
	for _, o := range list {
		orders = append(orders, &pbo.OrderInfo{
			Id:            int64(o.ID),
			OrderNo:       o.OrderNo,
			UserId:        int64(o.UserId),
			CarId:         int64(o.CarId),
			DriverId:      int64(o.DriverId),
			StartAddress:  o.StatusAddress,
			EndAddress:    o.EndAddress,
			StartLng:      o.StartLng,
			StartLat:      o.StartLat,
			EndLng:        strconv.FormatFloat(o.EngLng, 'f', 6, 64),
			EndLat:        strconv.FormatFloat(o.EngLat, 'f', 6, 64),
			Distance:      int32(o.Distance),
			Duration:      int32(o.Duration),
			Source:        int32(o.Source),
			EstimatePrice: o.EstimatePrice,
			ActualPrice:   o.ActualPrice,
			OrderStatus:   int32(o.OrderStatus),
			PayStatus:     int32(o.PayStatus),
			CreatedAt:     o.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:     o.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	log.Printf("用户订单历史记录查询成功：userId=%d, orderStatus=%d, page=%d, pageSize=%d, total=%d",
		r.UserId, r.OrderStatus, r.Page, r.PageSize, total)

	return &pbo.GetUserOrderListResp{
		Code:     200,
		Msg:      "查询成功",
		Orders:   orders,
		Total:    total,
		Page:     r.Page,
		PageSize: r.PageSize,
	}, nil
}

// PurchaseTicket 购票预订
// 用户在线预订车票（货车/顺风车），系统自动计算票价、生成订单号和票号，并返回支付链接
// POST /auth/order/purchase/ticket
// 安全：支付链接通过SSL/TLS加密传输
func (s *Service) PurchaseTicket(ctx context.Context, r *pbo.PurchaseTicketReq) (*pbo.PurchaseTicketResp, error) {
	// 1. 参数校验
	if r.StartAddress == "" || r.EndAddress == "" {
		return &pbo.PurchaseTicketResp{Code: 400, Msg: "出发地和目的地不能为空"}, nil
	}
	if r.StartLng < -180 || r.StartLng > 180 || r.StartLat < -90 || r.StartLat > 90 {
		return &pbo.PurchaseTicketResp{Code: 400, Msg: "出发地经纬度不合法"}, nil
	}
	if r.EndLng < -180 || r.EndLng > 180 || r.EndLat < -90 || r.EndLat > 90 {
		return &pbo.PurchaseTicketResp{Code: 400, Msg: "目的地经纬度不合法"}, nil
	}
	if r.DepartureTime <= time.Now().Unix() {
		return &pbo.PurchaseTicketResp{Code: 400, Msg: "发车时间不能是过去时间"}, nil
	}
	if r.BizType != 1 && r.BizType != 2 {
		return &pbo.PurchaseTicketResp{Code: 400, Msg: "业务类型无效（1-货车 2-顺风车）"}, nil
	}
	if r.TicketType <= 0 {
		r.TicketType = 1 // 默认单程
	}
	if r.TicketType != 1 && r.TicketType != 2 {
		return &pbo.PurchaseTicketResp{Code: 400, Msg: "票类型无效（1-单程 2-往返）"}, nil
	}
	if r.PassengerInfo == "" {
		return &pbo.PurchaseTicketResp{Code: 400, Msg: "乘客信息不能为空"}, nil
	}
	if r.UserId <= 0 {
		return &pbo.PurchaseTicketResp{Code: 400, Msg: "用户ID不合法"}, nil
	}

	// 2. 调用路线规划，计算距离和时长
	distanceMeter := 0
	durationSecond := 0
	if s.mapClient != nil {
		routeResp, err := s.mapClient.RoutePlan(ctx, &pbs.RoutePlanReq{
			Origin:      fmt.Sprintf("%f,%f", r.StartLng, r.StartLat),
			Destination: fmt.Sprintf("%f,%f", r.EndLng, r.EndLat),
		})
		if err != nil {
			log.Printf("购票路线规划失败：start=(%f,%f), end=(%f,%f), err=%v",
				r.StartLng, r.StartLat, r.EndLng, r.EndLat, err)
			// 路线规划失败不阻塞，使用直线距离估算
			distanceMeter = int(pkg.HaversineDistance(r.StartLat, r.StartLng, r.EndLat, r.EndLng))
			durationSecond = int(float64(distanceMeter) / 1000.0 / 40.0 * 3600) // 假设平均40km/h
		} else {
			distanceMeter = int(routeResp.Distance)
			durationSecond = int(routeResp.Duration)
		}
	} else {
		// 没有 mapClient，使用直线距离估算
		distanceMeter = int(pkg.HaversineDistance(r.StartLat, r.StartLng, r.EndLat, r.EndLng))
		durationSecond = int(float64(distanceMeter) / 1000.0 / 40.0 * 3600)
	}

	// 3. 计算票价
	distanceKM := float64(distanceMeter) / 1000.0
	var ticketPrice float64

	// 货车和顺风车票价规则不同
	if r.BizType == models.BizTypeTruck {
		// 货车：起步价15元/5km + 每公里3元
		basePrice := 15.0
		baseKM := 5.0
		perKM := 3.0
		if distanceKM <= baseKM {
			ticketPrice = basePrice
		} else {
			ticketPrice = basePrice + (distanceKM-baseKM)*perKM
		}
	} else {
		// 顺风车：起步价8元/3km + 每公里1.5元
		basePrice := 8.0
		baseKM := 3.0
		perKM := 1.5
		if distanceKM <= baseKM {
			ticketPrice = basePrice
		} else {
			ticketPrice = basePrice + (distanceKM-baseKM)*perKM
		}
	}

	// 往返票价 = 单程 x 1.8
	if r.TicketType == models.TicketTypeRound {
		ticketPrice = ticketPrice * 1.8
	}

	// 最低票价
	if ticketPrice < 10.0 {
		ticketPrice = 10.0
	}
	ticketPrice = math.Round(ticketPrice*100) / 100

	// 4. 生成订单号和票号
	orderNo := fmt.Sprintf("TKT%d%06d", time.Now().UnixNano()/1e6, 100000+time.Now().UnixNano()%900000)
	ticketNo := fmt.Sprintf("TC%d%06d", time.Now().Unix(), r.UserId%100000)

	// 5. 计算预计到达时间（发车时间 + 行驶时长）
	estArrivalTime := r.DepartureTime + int64(durationSecond)

	// 6. 票过期时间（发车后24小时）
	ticketExpireTime := time.Unix(r.DepartureTime, 0).Add(24 * time.Hour)

	// 7. 创建购票记录
	ticket := &models.PurchaseTickets{
		UserID:         int(r.UserId),
		OrderNo:        orderNo,
		TicketNo:       ticketNo,
		BizType:        int(r.BizType),
		TicketType:     int(r.TicketType),
		TicketStatus:   models.TicketStatusUnused,
		TicketPrice:    ticketPrice,
		StartAddress:   r.StartAddress,
		StartLng:       r.StartLng,
		StartLat:       r.StartLat,
		EndAddress:     r.EndAddress,
		EndLng:         r.EndLng,
		EndLat:         r.EndLat,
		Distance:       distanceMeter,
		Duration:       durationSecond,
		DepartureTime:  r.DepartureTime,
		EstArrivalTime: estArrivalTime,
		TicketExpireTime: ticketExpireTime,
		PassengerInfo:  r.PassengerInfo,
		PayStatus:      1, // 待支付
	}

	if err := config.DB.Create(ticket).Error; err != nil {
		log.Printf("创建购票记录失败：orderNo=%s, userId=%d, err=%v", orderNo, r.UserId, err)
		return &pbo.PurchaseTicketResp{Code: 500, Msg: "购票预订失败，请稍后重试"}, nil
	}

	// 8. 生成支付链接（默认支付宝）
	payURL := pkg.Alipay(orderNo, ticketPrice)

	log.Printf("购票预订成功：orderNo=%s, ticketNo=%s, bizType=%d, ticketType=%d, price=%.2f, userId=%d",
		orderNo, ticketNo, r.BizType, r.TicketType, ticketPrice, r.UserId)

	// 9. 返回结果
	return &pbo.PurchaseTicketResp{
		Code:           200,
		Msg:            "购票预订成功，请尽快完成支付",
		OrderNo:        orderNo,
		TicketNo:       ticketNo,
		TicketPrice:    ticketPrice,
		EstArrivalTime: estArrivalTime,
		TicketStatus:   int32(ticket.TicketStatus),
		PayUrl:         payURL,
	}, nil
}

// ApplyRefund 退票申请
// 用户提交退票请求，进入自动/人工审核流程
// POST /auth/order/apply/refund
func (s *Service) ApplyRefund(ctx context.Context, r *pbo.ApplyRefundReq) (*pbo.ApplyRefundResp, error) {
	// 1. 参数校验
	if r.OrderNo == "" {
		return &pbo.ApplyRefundResp{Code: 400, Msg: "订单编号不能为空"}, nil
	}
	if r.UserId <= 0 {
		return &pbo.ApplyRefundResp{Code: 400, Msg: "用户ID不合法"}, nil
	}
	if r.CancelReason < 1 || r.CancelReason > 6 {
		return &pbo.ApplyRefundResp{Code: 400, Msg: "取消原因无效（取值1-6）"}, nil
	}

	// 2. 查询订单是否存在且属于该用户
	var order models.Order
	if err := config.DB.Where("order_no = ? AND user_id = ?", r.OrderNo, r.UserId).First(&order).Error; err != nil {
		return &pbo.ApplyRefundResp{Code: 400, Msg: "订单不存在或不属于该用户"}, nil
	}

	// 3. 校验订单状态：只有已支付/已完成的订单才能申请退票
	if order.PayStatus != models.PayStatusPaid {
		return &pbo.ApplyRefundResp{Code: 400, Msg: "订单尚未支付，无法申请退票"}, nil
	}

	// 4. 防重复提交：检查是否已有进行中的退票申请
	var existingCount int64
	config.DB.Model(&models.Refund{}).
		Where("order_no = ? AND user_id = ? AND refund_status IN (1,2,3,4)", r.OrderNo, r.UserId).
		Count(&existingCount)
	if existingCount > 0 {
		return &pbo.ApplyRefundResp{Code: 400, Msg: "该订单已有进行中的退票申请，请勿重复提交"}, nil
	}

	// 5. 获取取消原因描述
	reasonDesc, ok := models.RefundReasonDesc[int(r.CancelReason)]
	if !ok {
		reasonDesc = "其他"
	}
	// 如果有补充说明，拼接到原因描述
	fullReason := reasonDesc
	if r.RefundReason != "" {
		fullReason = reasonDesc + "：" + r.RefundReason
	}

	// 6. 预计审核完成时间（当前时间 + 24小时）
	estReviewTime := time.Now().Add(24 * time.Hour).Format("2006-01-02 15:04:05")

	// 7. 创建退票申请记录
	refund := &models.Refund{
		OrderID:      int(order.ID),
		OrderNo:      r.OrderNo,
		UserID:       int(r.UserId),
		RefundType:   1, // 默认全额退款
		RefundAmount: order.ActualPrice,
		CancelReason: int(r.CancelReason),
		RefundReason: fullReason,
		RefundStatus: models.RefundStatusPending, // 待审核
		EstReviewTime: estReviewTime,
	}

	if err := config.DB.Create(refund).Error; err != nil {
		log.Printf("创建退票申请失败：orderNo=%s, userId=%d, err=%v", r.OrderNo, r.UserId, err)
		return &pbo.ApplyRefundResp{Code: 500, Msg: "退票申请提交失败，请稍后重试"}, nil
	}

	log.Printf("退票申请提交成功：orderNo=%s, userId=%d, refundId=%d, cancelReason=%d",
		r.OrderNo, r.UserId, refund.ID, r.CancelReason)

	// 8. 返回结果
	return &pbo.ApplyRefundResp{
		Code:          200,
		Msg:           "退票申请已提交，请等待审核",
		RefundId:      int64(refund.ID),
		RefundStatus:  int32(refund.RefundStatus),
		EstReviewTime: estReviewTime,
	}, nil
}

// GetRefundStatus 退款申请查询
// GET /api/user/refund/status
// 用户根据订单号查询退款申请的详细状态，包括退款金额、退款方式、审核进度等
func (s *Service) GetRefundStatus(ctx context.Context, r *pbo.GetRefundStatusReq) (*pbo.GetRefundStatusResp, error) {
	// 1. 参数校验
	if r.OrderNo == "" {
		return &pbo.GetRefundStatusResp{Code: 400, Msg: "订单编号不能为空"}, nil
	}
	if r.UserId <= 0 {
		return &pbo.GetRefundStatusResp{Code: 400, Msg: "用户ID不合法"}, nil
	}

	// 2. 查询退款申请记录（同时校验用户归属）
	var refund models.Refund
	err := config.DB.Where("order_no = ? AND user_id = ?", r.OrderNo, r.UserId).
		Order("created_at DESC").
		First(&refund).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &pbo.GetRefundStatusResp{Code: 404, Msg: "未找到该订单的退款申请记录"}, nil
		}
		log.Printf("查询退款记录失败：orderNo=%s, userId=%d, err=%v", r.OrderNo, r.UserId, err)
		return &pbo.GetRefundStatusResp{Code: 500, Msg: "查询退款记录失败"}, nil
	}

	// 3. 查询订单信息，获取支付方式等信息
	var order models.Order
	config.DB.Where("order_no = ?", r.OrderNo).First(&order)

	// 4. 查询支付记录，获取实际支付方式
	var payment models.Payment
	config.DB.Where("order_no = ?", r.OrderNo).First(&payment)

	// 5. 推断原路返还方式
	refundWay := "原路返回"
	if payment.PayType > 0 {
		switch payment.PayType {
		case 1:
			refundWay = "微信支付（原路返还）"
		case 2:
			refundWay = "支付宝（原路返还）"
		case 3:
			refundWay = "余额支付（原路返还）"
		}
	}

	// 6. 退款状态转中文描述
	statusDesc := getRefundStatusDesc(refund.RefundStatus)

	log.Printf("退款状态查询成功：orderNo=%s, userId=%d, refundStatus=%d, refundAmount=%.2f",
		r.OrderNo, r.UserId, refund.RefundStatus, refund.RefundAmount)

	// 7. 构建响应
	return &pbo.GetRefundStatusResp{
		Code:          200,
		Msg:           statusDesc,
		OrderNo:       refund.OrderNo,
		RefundAmount:  refund.RefundAmount,
		RefundType:    int32(refund.RefundType),
		RefundStatus:  int32(refund.RefundStatus),
		RefundReason:  refund.RefundReason,
		RefundWay:     refundWay,
		RefundTime:    refund.RefundTime,
		ReviewComment: refund.ReviewComment,
		ApplyTime:     refund.CreatedAt.Format("2006-01-02 15:04:05"),
		EstReviewTime: refund.EstReviewTime,
		CancelReason:  int32(refund.CancelReason),
	}, nil
}

// getRefundStatusDesc 退款状态码转中文描述
func getRefundStatusDesc(status int) string {
	switch status {
	case models.RefundStatusPending:
		return "待审核"
	case models.RefundStatusReviewing:
		return "审核中"
	case models.RefundStatusApproved:
		return "已通过，待退款"
	case models.RefundStatusRefunding:
		return "退款中"
	case models.RefundStatusSuccess:
		return "退款成功"
	case models.RefundStatusRejected:
		return "审核驳回"
	case models.RefundStatusFailed:
		return "退款失败"
	default:
		return "未知状态"
	}
}

// DriverBillList 司机收益发票查询
// GET /api/driver/bill/list
// 司机按日/周/月查看交易记录和收益汇总，确保收益实时透明
func (s *Service) DriverBillList(ctx context.Context, r *pbo.DriverBillListReq) (*pbo.DriverBillListResp, error) {
	// 1. 参数校验
	if r.DriverId <= 0 {
		return &pbo.DriverBillListResp{Code: 400, Msg: "司机ID不合法"}, nil
	}
	validRanges := map[string]bool{"day": true, "week": true, "month": true}
	if !validRanges[r.DateRange] {
		return &pbo.DriverBillListResp{Code: 400, Msg: "日期范围类型无效，请使用 day/week/month"}, nil
	}

	// 2. 计算日期范围
	now := time.Now()
	var startTime, endTime time.Time

	switch r.DateRange {
	case "day":
		if r.StartDate != "" {
			startTime, _ = time.Parse("2006-01-02", r.StartDate)
		} else {
			startTime = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		}
		endTime = startTime.Add(24 * time.Hour).Add(-time.Second)
	case "week":
		if r.StartDate != "" {
			startTime, _ = time.Parse("2006-01-02", r.StartDate)
		} else {
			weekday := now.Weekday()
			offset := int(time.Monday - weekday)
			if offset > 0 {
				offset = -6
			}
			startTime = time.Date(now.Year(), now.Month(), now.Day()+offset, 0, 0, 0, 0, now.Location())
		}
		endTime = startTime.Add(7 * 24 * time.Hour).Add(-time.Second)
	case "month":
		if r.StartDate != "" {
			startTime, _ = time.Parse("2006-01-02", r.StartDate)
			// 取当月1号
			startTime = time.Date(startTime.Year(), startTime.Month(), 1, 0, 0, 0, 0, startTime.Location())
		} else {
			startTime = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		}
		endTime = startTime.AddDate(0, 1, 0).Add(-time.Second)
	}

	// 如果传了 EndDate，使用 EndDate
	if r.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", r.EndDate)
		if err == nil {
			endTime = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 0, endDate.Location())
		}
	}

	// 3. 默认分页
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 {
		r.PageSize = 20
	}
	if r.PageSize > 100 {
		r.PageSize = 100
	}

	// 4. 查询该司机在时间范围内的已完成订单
	var orders []models.Order
	var total int64

	baseQuery := config.DB.Model(&models.Order{}).
		Where("driver_id = ? AND order_status = ? AND updated_at >= ? AND updated_at <= ?",
			r.DriverId, models.OrderStatusFinished, startTime, endTime)

	err := baseQuery.Count(&total).Error
	if err != nil {
		log.Printf("查询司机订单总数失败：driverId=%d, err=%v", r.DriverId, err)
		return &pbo.DriverBillListResp{Code: 500, Msg: "查询订单总数失败"}, nil
	}

	err = baseQuery.
		Order("updated_at DESC").
		Offset(int((r.Page - 1) * r.PageSize)).
		Limit(int(r.PageSize)).
		Find(&orders).Error
	if err != nil {
		log.Printf("查询司机订单列表失败：driverId=%d, err=%v", r.DriverId, err)
		return &pbo.DriverBillListResp{Code: 500, Msg: "查询订单列表失败"}, nil
	}

	// 5. 查询期间汇总数据
	var summary struct {
		TotalIncome float64
		TotalFee    float64
		TotalAmount float64
	}
	config.DB.Model(&models.Payment{}).
		Select("COALESCE(SUM(driver_income),0) as total_income, COALESCE(SUM(platform_fee),0) as total_fee, COALESCE(SUM(total_amount),0) as total_amount").
		Where("driver_id = ? AND pay_status = 1 AND updated_at >= ? AND updated_at <= ?",
			r.DriverId, startTime, endTime).
		Scan(&summary)

	// 6. 构建交易记录列表
	var items []*pbo.DriverBillItem
	for _, o := range orders {
		// 查询对应支付记录
		var payment models.Payment
		config.DB.Where("order_no = ?", o.OrderNo).First(&payment)

		// 结算状态
		var settleStatus int32
		var settleStatusDesc string
		if payment.PayStatus == 1 {
			settleStatus = 2
			settleStatusDesc = "已结算"
		} else if payment.PayStatus == 2 {
			settleStatus = 3
			settleStatusDesc = "结算失败"
		} else {
			settleStatus = 1
			settleStatusDesc = "待结算"
		}

		// 订单完成时间
		finishTime := o.UpdatedAt.Format("2006-01-02 15:04:05")

		items = append(items, &pbo.DriverBillItem{
			OrderNo:          o.OrderNo,
			Amount:           o.ActualPrice,
			PlatformFee:      payment.PlatformFee,
			DriverIncome:     payment.DriverIncome,
			FinishTime:       finishTime,
			SettleStatus:     settleStatus,
			SettleStatusDesc: settleStatusDesc,
			StartAddress:     o.StatusAddress,
			EndAddress:       o.EndAddress,
		})
	}

	log.Printf("司机收益发票查询成功：driverId=%d, dateRange=%s, startDate=%s, endDate=%s, total=%d",
		r.DriverId, r.DateRange, startTime.Format("2006-01-02"), endTime.Format("2006-01-02"), total)

	return &pbo.DriverBillListResp{
		Code:        200,
		Msg:         "查询成功",
		List:        items,
		Total:       total,
		TotalIncome: summary.TotalIncome,
		TotalFee:    summary.TotalFee,
		TotalAmount: summary.TotalAmount,
		Page:        r.Page,
		PageSize:    r.PageSize,
	}, nil
}

func (s *Service) AliPayRefund(ctx context.Context, req *pbo.AliPayRefundReq) (*pbo.AliPayRefundResp, error) {
	total := fmt.Sprintf("%v", req.Total)
	msg := pkg.Refund(req.OrderNo, total)
	return &pbo.AliPayRefundResp{
		Msg: msg,
	}, nil
}

// DisputeReport 账单差异反馈（争议上报）
// POST /api/driver/dispute/report
// 司机在账目不平（里程/时长/费用计算等争议）时上报争议工单，启动"争议解决流程"
func (s *Service) DisputeReport(ctx context.Context, r *pbo.DisputeReportReq) (*pbo.DisputeReportResp, error) {
	// 1. 参数校验
	if r.OrderNo == "" {
		return &pbo.DisputeReportResp{Code: 400, Msg: "订单号不能为空"}, nil
	}
	if r.DriverId <= 0 {
		return &pbo.DisputeReportResp{Code: 400, Msg: "司机ID不合法"}, nil
	}
	if r.DisputeType < 1 || r.DisputeType > 6 {
		return &pbo.DisputeReportResp{Code: 400, Msg: "争议类型无效（取值1-6）"}, nil
	}
	if r.Description == "" {
		return &pbo.DisputeReportResp{Code: 400, Msg: "争议描述不能为空"}, nil
	}

	// 2. 校验订单存在且该订单属于该司机
	var order models.Order
	if err := config.DB.Where("order_no = ? AND driver_id = ?", r.OrderNo, r.DriverId).First(&order).Error; err != nil {
		return &pbo.DisputeReportResp{Code: 400, Msg: "订单不存在或不属于该司机"}, nil
	}

	// 3. 校验订单状态：只有已完成/已支付订单才能发起争议
	if order.OrderStatus != models.OrderStatusFinished {
		return &pbo.DisputeReportResp{Code: 400, Msg: "仅已完成订单可发起争议"}, nil
	}

	// 4. 检查是否已有进行中的争议工单（防重复提交）
	var existingCount int64
	config.DB.Model(&models.Controversy{}).
		Where("order_no = ? AND user_id = ? AND status IN (1,2)", r.OrderNo, r.DriverId).
		Count(&existingCount)
	if existingCount > 0 {
		return &pbo.DisputeReportResp{Code: 400, Msg: "该订单已有进行中的争议工单，请勿重复提交"}, nil
	}

	// 5. 生成争议工单编号
	ticketNo := fmt.Sprintf("DSP%d%06d", time.Now().Unix(), r.DriverId%100000)

	// 6. 获取争议类型描述
	disputeTypeDesc := getDisputeTypeDesc(int(r.DisputeType))

	// 7. 创建争议工单记录
	controversy := &models.Controversy{
		UserID:      int(r.DriverId),
		OrderNo:     r.OrderNo,
		TicketNo:    ticketNo,
		DisputeType: int(r.DisputeType),
		Content:     fmt.Sprintf("[%s] %s", disputeTypeDesc, r.Description),
		Status:      models.DisputeStatusPending, // 1-待处理
	}

	if err := config.DB.Create(controversy).Error; err != nil {
		log.Printf("创建争议工单失败：orderNo=%s, driverId=%d, err=%v", r.OrderNo, r.DriverId, err)
		return &pbo.DisputeReportResp{Code: 500, Msg: "争议工单创建失败，请稍后重试"}, nil
	}

	log.Printf("争议工单创建成功：ticketNo=%s, orderNo=%s, driverId=%d, disputeType=%d",
		ticketNo, r.OrderNo, r.DriverId, r.DisputeType)

	// 8. 返回工单信息
	return &pbo.DisputeReportResp{
		Code:      200,
		Msg:       "争议工单提交成功，我们将尽快核实处理",
		TicketNo:  ticketNo,
		Status:    int32(controversy.Status),
		CreatedAt: controversy.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// getDisputeTypeDesc 争议类型转中文描述
func getDisputeTypeDesc(t int) string {
	switch t {
	case models.DisputeTypeMileage:
		return "里程偏差"
	case models.DisputeTypeDuration:
		return "时长偏差"
	case models.DisputeTypeCalc:
		return "费用计算错误"
	case models.DisputeTypeToll:
		return "过路费争议"
	case models.DisputeTypeNight:
		return "夜间费争议"
	case models.DisputeTypeOther:
		return "其他"
	default:
		return "未知类型"
	}
}

// UpdateTripStatus 行程状态更新
// PUT /auth/order/trip/status
// 司机上报行程阶段变化（前往中→载客中→已到达→行程结束）
// 后台可实时监控司机是否在载客途中，动态刷新订单状态
// 返回：状态更新成功标志、当前行程状态、下一步操作指引
func (s *Service) UpdateTripStatus(ctx context.Context, r *pbo.UpdateTripStatusReq) (*pbo.UpdateTripStatusResp, error) {
	// 1. 参数校验
	if r.OrderNo == "" {
		return &pbo.UpdateTripStatusResp{Code: 400, Msg: "订单编号不能为空"}, nil
	}
	if r.DriverId <= 0 {
		return &pbo.UpdateTripStatusResp{Code: 400, Msg: "司机ID不合法"}, nil
	}
	if r.TargetStatus < models.TripStatusHeading || r.TargetStatus > models.TripStatusFinished {
		return &pbo.UpdateTripStatusResp{Code: 400, Msg: "目标行程状态无效（1-前往中 2-载客中 3-已到达 4-行程结束）"}, nil
	}

	// 2. 查询订单并校验归属
	var order models.Order
	if err := config.DB.Where("order_no = ? AND driver_id = ?", r.OrderNo, r.DriverId).First(&order).Error; err != nil {
		return &pbo.UpdateTripStatusResp{Code: 404, Msg: "订单不存在或不属于该司机"}, nil
	}

	// 3. 在事务中更新行程状态
	var targetStatus int = int(r.TargetStatus)
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		return order.UpdateTripStatus(tx, targetStatus)
	})
	if err != nil {
		log.Printf("行程状态更新失败：orderNo=%s, driverId=%d, targetStatus=%d, err=%v",
			r.OrderNo, r.DriverId, r.TargetStatus, err)
		return &pbo.UpdateTripStatusResp{Code: 500, Msg: err.Error()}, nil
	}

	// 4. 重新查询更新后的状态
	config.DB.Where("order_no = ?", r.OrderNo).First(&order)

	// 5. 获取状态描述和下一步操作指引
	statusDesc := models.GetTripStatusDesc(order.TripStatus)
	nextAction := models.GetNextAction(order.TripStatus)

	log.Printf("行程状态更新成功：orderNo=%s, driverId=%d, tripStatus=%d(%s), nextAction=%s",
		r.OrderNo, r.DriverId, order.TripStatus, statusDesc, nextAction)

	return &pbo.UpdateTripStatusResp{
		Code:          200,
		Msg:           "行程状态已更新为" + statusDesc,
		Success:       true,
		OrderNo:       order.OrderNo,
		CurrentStatus: int32(order.TripStatus),
		NextAction:    nextAction,
	}, nil
}

// BillCheck 账单核对
// 乘客通过订单号+用户ID核对行程实际行驶情况与收费是否一致
// 返回：行程起终点、费用明细（基础费、里程费、折扣抵扣额）、支付状态等
func (s *Service) BillCheck(ctx context.Context, r *pbo.BillCheckReq) (*pbo.BillCheckResp, error) {
	// 1. 参数校验
	if r.OrderNo == "" {
		return nil, errors.New("订单号不能为空")
	}
	if r.UserId <= 0 {
		return nil, errors.New("用户ID不合法")
	}

	// 2. 查询订单（同时校验归属）
	var order models.Order
	if err := config.DB.Where("order_no = ? AND user_id = ?", r.OrderNo, r.UserId).First(&order).Error; err != nil {
		return nil, errors.New("订单不存在或不属于该用户")
	}

	// 3. 查询支付记录
	var payment models.Payment
	config.DB.Where("order_no = ?", r.OrderNo).First(&payment)

	// 4. 计算费用明细
	distanceKM := float64(order.Distance) / 1000.0 // 米转公里
	durationMin := float64(order.Duration) / 60.0   // 秒转分钟

	var isPremium bool
	// 如果有关联车辆，可根据车型判断是否为专车
	if order.CarId > 0 {
		var car models.Car
		if err := config.DB.Where("id = ?", order.CarId).First(&car).Error; err == nil {
			// 假设车型ID>=2为专车
			if car.CarType >= 2 {
				isPremium = true
			}
		}
	}

	// 计算费用明细
	breakdown := CalcFareBreakdown(distanceKM, durationMin, isPremium, 0)

	// 5. 计算折扣/优惠券抵扣金额（预估价格 - 实际价格）
	discount := order.EstimatePrice - order.ActualPrice
	if discount < 0 {
		discount = 0
	}

	// 6. 构建费用明细列表
	feeItems := []*pbo.BillCheckItem{
		{
			Name:   "起步价",
			Amount: breakdown.BaseFee,
			Desc:   fmt.Sprintf("包含%.0f公里基础里程", BaseKM),
		},
		{
			Name:   "里程费",
			Amount: breakdown.MileageFee,
			Desc:   fmt.Sprintf("超出起步里程后，%.2f公里 x %.1f元/公里", distanceKM-BaseKM, NormalFarePerKM),
		},
		{
			Name:   "时长费",
			Amount: breakdown.DurationFee,
			Desc:   fmt.Sprintf("超出10分钟后，%.1f分钟 x %.1f元/分钟", durationMin-10, DurationFeePerMin),
		},
	}

	// 夜间附加费
	if breakdown.NightFee > 0 {
		feeItems = append(feeItems, &pbo.BillCheckItem{
			Name:   "夜间附加费",
			Amount: breakdown.NightFee,
			Desc:   "夜间时段(23:00-06:00)加价30%",
		})
	}

	// 过路费
	if breakdown.TollFee > 0 {
		feeItems = append(feeItems, &pbo.BillCheckItem{
			Name:   "过路费",
			Amount: breakdown.TollFee,
			Desc:   "实报实销",
		})
	}

	// 折扣/优惠券抵扣
	if discount > 0 {
		feeItems = append(feeItems, &pbo.BillCheckItem{
			Name:   "优惠券抵扣",
			Amount: -discount,
			Desc:   fmt.Sprintf("优惠券抵扣 ¥%.2f", discount),
		})
	}

	// 7. 获取支付方式描述
	payTypeDesc := "未支付"
	if payment.PayType > 0 {
		switch payment.PayType {
		case 1:
			payTypeDesc = "微信支付"
		case 2:
			payTypeDesc = "支付宝"
		case 3:
			payTypeDesc = "余额支付"
		}
	}
	if order.PayStatus == models.PayStatusPaid {
		payTypeDesc = payTypeDesc + "（已支付）"
	} else if order.PayStatus == models.PayStatusWaiting {
		payTypeDesc = payTypeDesc + "（待支付）"
	}

	// 8. 获取完成时间
	finishedAt := ""
	if order.OrderStatus == models.OrderStatusFinished {
		finishedAt = order.UpdatedAt.Format("2006-01-02 15:04:05")
	}

	// 9. 实付金额
	paidAmount := float64(0)
	if order.PayStatus == models.PayStatusPaid {
		paidAmount = order.ActualPrice
	}

	// 10. 构建响应
	resp := &pbo.BillCheckResp{
		OrderNo:       order.OrderNo,
		UserId:        int64(order.UserId),
		StartAddress:  order.StatusAddress,
		EndAddress:    order.EndAddress,
		StartLng:      order.StartLng,
		StartLat:      order.StartLat,
		EndLng:        order.EngLng,
		EndLat:        order.EngLat,
		Distance:      int32(order.Distance),
		Duration:      int32(order.Duration),
		EstimatePrice: order.EstimatePrice,
		ActualPrice:   order.ActualPrice,
		Discount:      discount,
		FeeItems:      feeItems,
		OrderStatus:   int32(order.OrderStatus),
		PayStatus:     int32(order.PayStatus),
		CreatedAt:     order.CreatedAt.Format("2006-01-02 15:04:05"),
		FinishedAt:    finishedAt,
		PaidAmount:    paidAmount,
		PayTypeDesc:   payTypeDesc,
	}

	return resp, nil
}
