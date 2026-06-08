package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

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

// 预定义哨兵错误，避免每次调用 errors.New 分配新 error 对象
var (
	ErrInvalidUserId            = errors.New("用户ID不合法")
	ErrInvalidOrderNo           = errors.New("订单号不能为空")
	ErrStartAddressEmpty        = errors.New("出发地不能为空")
	ErrInvalidCoordinates       = errors.New("经纬度不合法")
	ErrInvalidDistanceOrDur     = errors.New("里程或时长不合法")
	ErrSnowFailed               = errors.New("订单号生成失败")
	ErrOrderAddFailed           = errors.New("订单添加失败，请稍后重试")
	ErrMapClientNotInit         = errors.New("mapClient 未初始化")
	ErrAmapNotInit              = errors.New("amap 客户端未初始化")
	ErrParamIncomplete          = errors.New("参数不全：userId、起点、终点不能为空")
	ErrQueryOngoingFailed       = errors.New("查询进行中订单失败")
	ErrQueryTotalFailed         = errors.New("查询订单总数失败")
	ErrQueryHistoryFailed       = errors.New("查询历史订单失败")
	ErrOrderNotFound            = errors.New("订单不存在")
	ErrOnlyPassenger            = errors.New("只有乘客可以发布行程")
	ErrStartAddrParseFail       = errors.New("起点地址解析失败")
	ErrEndAddrParseFail         = errors.New("终点地址解析失败")
	ErrOrderDetailQueryFail     = errors.New("订单详细查询失败")
	ErrOrderInfoEmpty           = errors.New("订单信息不能为空")
	ErrInvalidCommentRole       = errors.New("评价角色无效（1-乘客评价司机, 2-司机评价乘客）")
	ErrInvalidScore             = errors.New("评分必须在1-5之间")
	ErrOnlyFinishedCanComment   = errors.New("仅已完成订单可以评价")
	ErrIdempotencyKeyEmpty      = errors.New("幂等键（idempotency_key）不能为空")
	ErrCancelReasonInvalid      = errors.New("取消原因无效（取值1-6）")
	ErrReDispatchReasonInvalid  = errors.New("改派原因无效（取值1-4）")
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
		return nil, ErrInvalidUserId
	}
	if r.StatusAddress == "" {
		return nil, ErrStartAddressEmpty
	}
	if r.StartLng < -180 || r.StartLng > 180 || r.StartLat < -90 || r.StartLat > 90 {
		return nil, ErrInvalidCoordinates
	}
	if r.Distance <= 0 || r.Duration <= 0 {
		return nil, ErrInvalidDistanceOrDur
	}

	orderNo := pkg.Snow()
	if orderNo == 0 {
		return nil, ErrSnowFailed
	}

	// 预计算 orderNo 的字符串表示，避免重复 strconv.FormatInt 调用（每个创建 3 次）
	orderNoStr := strconv.FormatInt(orderNo, 10)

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
				return nil, fmt.Errorf("当前地址(%s)不在优惠券适用范围内", city)
			}
		}
	}

	estimatePrice := float64(r.Distance) * 2.5
	estimatePrice -= discount

	fareCfg := pkg.FareConfig{
		BasePrice: 10.0,
		BaseKM:    3.0,
		PerKM:     2.0,
		MinPrice:  12.0,
	}
	estimatePrice = pkg.CalcFare(float64(r.Distance), fareCfg)
	order := models.Order{
		OrderNo:       orderNoStr,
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
		return order.CreateOrder(tx)
	})
	if err != nil {
		log.Printf("订单事务提交失败：orderNo=%v, err=%v", orderNo, err)
		return nil, ErrOrderAddFailed
	}

	log.Printf("乘客下单成功：orderNo=%v, userId=%d", orderNo, order.UserId)

	orderCart := models.OrderCartDate{
		OrderNo:       orderNoStr,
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
		OrderNo:       orderNoStr,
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
		return nil, ErrMapClientNotInit
	}
	if s.Amap == nil {
		return nil, ErrAmapNotInit
	}
	// 1. 参数校验
	if r.UserId == 0 || r.StartAddress == "" || r.EndAddress == "" {
		return nil, ErrParamIncomplete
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
	originStr := strconv.FormatFloat(startLng, 'f', 6, 64) + "," + strconv.FormatFloat(startLat, 'f', 6, 64)
	destStr := strconv.FormatFloat(endLng, 'f', 6, 64) + "," + strconv.FormatFloat(endLat, 'f', 6, 64)
	routeResp, err := s.mapClient.RoutePlan(ctx, &pbs.RoutePlanReq{
		Origin:      originStr,
		Destination: destStr,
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
	now := time.Now().UnixNano()
	orderNo := "ORD" + strconv.FormatInt(now, 10) + strconv.Itoa(100000+int(now%900000))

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
		return nil, ErrQueryOngoingFailed
	}

	orders := make([]*pbo.OrderInfo, 0, len(list))
	for _, o := range list {
		endLng := strconv.FormatFloat(o.EngLng, 'f', 6, 64)
		endLat := strconv.FormatFloat(o.EngLat, 'f', 6, 64)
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
			EndLng:        endLng,
			EndLat:        endLat,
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
		return nil, ErrOrderNotFound
	}

	endLngStr := strconv.FormatFloat(order.EngLng, 'f', 6, 64)
	endLatStr := strconv.FormatFloat(order.EngLat, 'f', 6, 64)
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
			EndLng:        endLngStr,
			EndLat:        endLatStr,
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
	entries := make([]statusEntry, 0, len(idempotencyLogs)+len(reDispatchRecords))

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
	//sort.Slice(entries, func(i, j int) bool {
	//	return entries[i].createdAt.Before(entries[j].createdAt)
	//})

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
		return nil, ErrQueryTotalFailed
	}

	err = query.
		Order("created_at DESC").
		Offset(int((r.Page - 1) * r.PageSize)).
		Limit(int(r.PageSize)).
		Find(&list).Error
	if err != nil {
		return nil, ErrQueryHistoryFailed
	}

	orders := make([]*pbo.OrderInfo, 0, len(list))
	for _, o := range list {
		endLng := strconv.FormatFloat(o.EngLng, 'f', 6, 64)
		endLat := strconv.FormatFloat(o.EngLat, 'f', 6, 64)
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
			EndLng:        endLng,
			EndLat:        endLat,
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
		return nil, ErrOnlyPassenger
	}
	// 1. 解析起点地址为经纬度
	startLng, startLat, err := s.Amap.GeoCode(req.StartPoint.Desc, "")
	fmt.Println(startLng, startLat, err)
	if err != nil {

		return nil, ErrStartAddrParseFail
	}

	// 2. 解析终点地址为经纬度（这里的err已经声明过，不能再用 :=）
	endLng, endLat, err := s.Amap.GeoCode(req.EndPoint.Desc, "")
	fmt.Println(endLng, endLat)
	if err != nil {

		return nil, ErrEndAddrParseFail
	}

	// 3. 生成订单号
	originStr := strconv.FormatFloat(startLng, 'f', 6, 64) + "," + strconv.FormatFloat(startLat, 'f', 6, 64)
	destStr := strconv.FormatFloat(endLng, 'f', 6, 64) + "," + strconv.FormatFloat(endLat, 'f', 6, 64)
	routeResp, err := s.mapClient.RoutePlan(ctx, &pbs.RoutePlanReq{
		Origin:      originStr,
		Destination: destStr,
	})
	if err != nil {
		log.Printf("路线规划失败：%v", err)
		return nil, fmt.Errorf("路线规划失败：%w", err)
	}
	orderNo := "TRIP" + strconv.FormatInt(time.Now().Unix(), 10)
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
	plist := make([]*pbo.FinancialControlData, 0, len(list))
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
		return nil, ErrOrderDetailQueryFail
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
		return &pbo.CreateCommentResp{Code: 500, Msg: ErrOrderInfoEmpty.Error()}, nil
	}
	if req.Role != 1 && req.Role != 2 {
		return &pbo.CreateCommentResp{Code: 500, Msg: ErrInvalidCommentRole.Error()}, nil
	}
	if req.Score < 1 || req.Score > 5 {
		return &pbo.CreateCommentResp{Code: 500, Msg: ErrInvalidScore.Error()}, nil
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
		return &pbo.CreateCommentResp{Code: 500, Msg: ErrOrderNotFound.Error()}, nil
	}
	if order.OrderStatus != models.OrderStatusFinished {
		return &pbo.CreateCommentResp{Code: 500, Msg: ErrOnlyFinishedCanComment.Error()}, nil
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
		return &pbo.CancelOrderResp{Success: false, Code: 400, Msg: ErrInvalidOrderNo.Error()}, nil
	}
	if r.UserId <= 0 {
		return &pbo.CancelOrderResp{Success: false, Code: 400, Msg: ErrInvalidUserId.Error()}, nil
	}
	if r.IdempotencyKey == "" {
		return &pbo.CancelOrderResp{Success: false, Code: 400, Msg: ErrIdempotencyKeyEmpty.Error()}, nil
	}
	// 取消原因校验：1-6
	if r.CancelReason < 1 || r.CancelReason > 6 {
		return &pbo.CancelOrderResp{Success: false, Code: 400, Msg: ErrCancelReasonInvalid.Error()}, nil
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
		return &pbo.ReDispatchOrderResp{Success: false, Code: 400, Msg: ErrInvalidOrderNo.Error()}, nil
	}
	if r.UserId <= 0 {
		return &pbo.ReDispatchOrderResp{Success: false, Code: 400, Msg: ErrInvalidUserId.Error()}, nil
	}
	if r.IdempotencyKey == "" {
		return &pbo.ReDispatchOrderResp{Success: false, Code: 400, Msg: ErrIdempotencyKeyEmpty.Error()}, nil
	}
	if r.Reason < 1 || r.Reason > 4 {
		return &pbo.ReDispatchOrderResp{Success: false, Code: 400, Msg: ErrReDispatchReasonInvalid.Error()}, nil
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
