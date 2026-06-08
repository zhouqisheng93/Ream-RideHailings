package api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"strconv"
	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/middleware"
	"taxi25k/common/models"
	"taxi25k/common/pkg"
	pbo "taxi25k/common/proto/order"
	"taxi25k/order_srv/dao"
	"time"
)

// OrderPassengerAdd 乘客下单
func OrderPassengerAdd(c *gin.Context) {
	var form request.OrderPassengerAddRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.OrderClient.OrderPassengerAdd(c, &pbo.OrderPassengerAddReq{
		UserId:        int64(form.UserId),
		StatusAddress: form.StatusAddress,
		StartLng:      float32(form.StartLng),
		StartLat:      float32(form.StartLat),
		Distance:      int64(form.Distance),
		Duration:      int64(form.Duration),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

// EstimatePrice 预估价格
func EstimatePrice(c *gin.Context) {
	var form request.EstimatePriceRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.OrderClient.EstimatePrice(c, &pbo.EstimatePriceReq{
		StartAddress: form.StatusAddress,
		StartLng:     form.StartLng,
		StartLat:     form.StartLat,
		EndAddress:   form.EndAddress,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

// CreateOrder 创建订单
func CreateOrder(c *gin.Context) {
	var form request.CreateOrderRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.OrderClient.CreateOrder(c, &pbo.CreateOrderReq{
		UserId:       int64(form.UserId),
		StartAddress: form.StatusAddress,
		EndAddress:   form.EndAddress,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

// GetOngoingOrders 获取进行中订单
func GetOngoingOrders(c *gin.Context) {
	var form request.GetOngoingOrdersRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	uid := middleware.GetHeaderId(c)
	r, err := config.OrderClient.GetOngoingOrders(c, &pbo.GetOngoingOrdersReq{
		UserId: int64(uid),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
	}

}

func TripPublish(c *gin.Context) {
	var form request.TripPublishRequest

	// 1. 绑定请求参数
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 将日期字符串（2026-01-02）转为 Unix 时间戳
	var departureTs int64
	if t, err := time.Parse("2006-01-02", form.DepartureTime); err == nil {
		departureTs = t.Unix()
	} else if ts, err := strconv.ParseInt(form.DepartureTime, 10, 64); err == nil {
		departureTs = ts
	}

	// 2. 调用 order-srv 的 gRPC 接口
	resp, err := config.OrderClient.TripPublish(c, &pbo.TripPublishRequest{
		UserId:        int64(form.UserId),
		DepartureTime: departureTs,
		SpecialNeeds:  form.SpecialNeeds,
		StartPoint: &pbo.Point{
			Desc: form.StartAddress, // 起点地址文本
		},
		EndPoint: &pbo.Point{
			Desc: form.EndAddress, // 终点地址文本
		},
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, resp)
		return
	}
}

// CancelOrder 取消订单
func CancelOrder(c *gin.Context) {
	var form request.CancelOrderRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	uid := middleware.GetHeaderId(c)
	r, err := config.OrderClient.CancelOrder(c, &pbo.CancelOrderReq{
		OrderNo: form.OrderNo,
		UserId:  int64(uid),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

// GetOrderDetail 获取订单详情
func GetOrderDetail(c *gin.Context) {
	var form request.GetOrderDetailRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.OrderClient.GetOrderDetail(c, &pbo.GetOrderDetailReq{
		OrderNo: form.OrderNo,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

// GetHistoryOrders 获取订单
func GetHistoryOrders(c *gin.Context) {
	var form request.GetHistoryOrdersRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	uid := middleware.GetHeaderId(c)
	r, err := config.OrderClient.GetHistoryOrders(c, &pbo.GetHistoryOrdersReq{
		UserId:   int64(uid),
		Page:     int32(form.Page),
		PageSize: int32(form.PageSize),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

// GetUserOrderList 用户订单历史记录
// POST /auth/order/user/list
// 用户查看个人历史出行记录，支持按订单状态筛选（待接单/进行中/已完成/已取消）
// 请求参数：订单状态（0-全部）、页码、每页条数
// 返回：订单列表（含订单号、时间、起终点、业务类型、金额等）
func GetUserOrderList(c *gin.Context) {
	var form request.GetUserOrderListRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 校验订单状态筛选值（0表示全部）
	if form.OrderStatus < 0 || form.OrderStatus > 4 {
		pkg.FailResponse(c, "订单状态无效（0-全部 1-待接单 2-进行中 3-已完成 4-已取消）")
		return
	}

	// 默认分页
	if form.Page <= 0 {
		form.Page = 1
	}
	if form.PageSize <= 0 {
		form.PageSize = 20
	}
	if form.PageSize > 100 {
		form.PageSize = 100
	}

	// 从token中获取用户ID
	uid := middleware.GetHeaderId(c)

	r, err := config.OrderClient.GetUserOrderList(c, &pbo.GetUserOrderListReq{
		UserId:      int64(uid),
		OrderStatus: form.OrderStatus,
		Page:        form.Page,
		PageSize:    form.PageSize,
	})
	if err != nil {
		pkg.FailResponse(c, "查询订单列表失败: "+err.Error())
		return
	}

	if r.Code != 200 {
		pkg.FailResponse(c, r.Msg)
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"orders":    r.Orders,
		"total":     r.Total,
		"page":      r.Page,
		"page_size": r.PageSize,
	})
}

// CreateComment 创建评价（乘客评价司机 / 司机评价乘客）
func CreateComment(c *gin.Context) {
	var form request.CreateCommentRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.OrderClient.CreateComment(c, &pbo.CreateCommentReq{
		OrderId:  int64(form.OrderID),
		OrderNo:  form.OrderNo,
		UserId:   int64(form.UserID),
		DriverId: int64(form.DriverID),
		Role:     int32(form.Role),
		Score:    int32(form.Score),
		Content:  form.Content,
		Tags:     form.Tags,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	if r.Code != 200 {
		pkg.FailResponse(c, r.Msg)
		return
	}
	pkg.SuccessResponse(c, r)
}

// GetComments 查询评价列表
func GetComments(c *gin.Context) {
	var form request.GetCommentsRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.OrderClient.GetComments(c, &pbo.GetCommentsReq{
		OrderId:  int64(form.OrderID),
		DriverId: int64(form.DriverID),
		UserId:   int64(form.UserID),
		Role:     int32(form.Role),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	if r.Code != 200 {
		pkg.FailResponse(c, r.Msg)
		return
	}
	pkg.SuccessResponse(c, r.List)
}

// ReDispatchOrder 订单改派 — 触发派单引擎重算，记录完整改派链路
// @Summary POST /api/v1/orders/{order_id}/re-dispatch
// @Description 订单改派（幂等键防重提交，重置订单回待接单状态，记录改派链路）
// @Tags Orders
// @Param order_id path string true "订单编号"
// @Param idempotency_key formData string true "客户端生成UUID幂等键"
// @Param reason formData int true "改派原因 1-司机拒单 2-司机超时 3-乘客要求 4-系统调度"
// @Param remark formData string false "备注"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/orders/{order_id}/re-dispatch [post]
func ReDispatchOrder(c *gin.Context) {
	var form request.ReDispatchOrderRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	uid := middleware.GetHeaderId(c)

	r, err := config.OrderClient.ReDispatchOrder(c, &pbo.ReDispatchOrderReq{
		OrderNo:        form.OrderNo,
		UserId:         int64(uid),
		Reason:         form.Reason,
		IdempotencyKey: form.IdempotencyKey,
		Remark:         form.Remark,
	})
	if err != nil {
		pkg.FailResponse(c, "订单改派失败: "+err.Error())
		return
	}

	if !r.Success {
		c.JSON(200, gin.H{
			"code": r.Code,
			"msg":  r.Msg,
		})
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"msg":              r.Msg,
		"dispatch_round":   r.DispatchRound,
		"old_driver_id":    r.OldDriverId,
		"old_order_status": r.OldOrderStatus,
		"idempotency_key":  form.IdempotencyKey,
	})
}

// SearchOrders 订单组合搜索
// @Summary GET /api/v1/orders — 支持按订单来源、状态、创建时间、车牌号组合搜索与多字段排序
// @Description 利用MySQL联合索引idx_order_full_search(source, order_status, created_at)进行加速查询
// @Tags Orders
func SearchOrders(c *gin.Context) {
	var form request.SearchOrdersRequest
	if err := c.ShouldBindQuery(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 默认值
	if form.Page <= 0 {
		form.Page = 1
	}
	if form.PageSize <= 0 {
		form.PageSize = 20
	}
	if form.PageSize > 100 {
		form.PageSize = 100
	}

	orderDAO := dao.NewOrderDAO(config.DB)
	result, err := orderDAO.SearchOrders(
		int32(form.Source),
		int32(form.Status),
		form.StartTime,
		form.EndTime,
		form.PlateNo,
		form.SortField,
		form.SortOrder,
		form.Page,
		form.PageSize,
	)
	if err != nil {
		pkg.FailResponse(c, "订单搜索失败: "+err.Error())
		return
	}

	// 构建包含车牌号的响应列表
	type OrderItem struct {
		ID            uint    `json:"id"`
		OrderNo       string  `json:"order_no"`
		UserId        int     `json:"user_id"`
		DriverId      int     `json:"driver_id"`
		CarId         int     `json:"car_id"`
		PlateNo       string  `json:"plate_no"`
		Source        int     `json:"source"`
		StatusAddress string  `json:"status_address"`
		StartLng      float64 `json:"start_lng"`
		StartLat      float64 `json:"start_lat"`
		EndAddress    string  `json:"end_address"`
		EstimatePrice float64 `json:"estimate_price"`
		ActualPrice   float64 `json:"actual_price"`
		Distance      int     `json:"distance"`
		Duration      int     `json:"duration"`
		OrderStatus   int     `json:"order_status"`
		PayStatus     int     `json:"pay_status"`
		CreatedAt     string  `json:"created_at"`
		UpdatedAt     string  `json:"updated_at"`
	}

	var items []OrderItem
	for _, o := range result.List {
		items = append(items, OrderItem{
			ID:            o.ID,
			OrderNo:       o.OrderNo,
			UserId:        o.UserId,
			DriverId:      o.DriverId,
			CarId:         o.CarId,
			PlateNo:       o.PlateNo,
			Source:        o.Source,
			StatusAddress: o.StatusAddress,
			StartLng:      o.StartLng,
			StartLat:      o.StartLat,
			EndAddress:    o.EndAddress,
			EstimatePrice: o.EstimatePrice,
			ActualPrice:   o.ActualPrice,
			Distance:      o.Distance,
			Duration:      o.Duration,
			OrderStatus:   o.OrderStatus,
			PayStatus:     o.PayStatus,
			CreatedAt:     o.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:     o.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	pkg.SuccessResponse(c, gin.H{
		"list":      items,
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

// GetOrderStats 订单聚合统计接口
// @Summary GET /api/v1/orders/stats — 各状态订单聚合统计 + 来源分布 + 今日数据
// @Description 百万级优化：单次SQL完成全部聚合（GROUP BY + CASE WHEN），查询时延 < 1s
// @Tags Orders
// @Param source query int false "订单来源过滤 1-普通打车 2-顺风车"
// @Param status query int false "订单状态过滤 1-待接单 2-行程中 3-已完成 4-已取消"
// @Param start_time query int false "创建时间起始(Unix秒)"
// @Param end_time query int false "创建时间截止(Unix秒)"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/orders/stats [get]
func GetOrderStats(c *gin.Context) {
	var form request.OrderStatsRequest
	if err := c.ShouldBindQuery(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	orderDAO := dao.NewOrderDAO(config.DB)
	result, err := orderDAO.GetOrderStats(form.Source, form.Status, form.StartTime, form.EndTime)
	if err != nil {
		pkg.FailResponse(c, "订单统计失败: "+err.Error())
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"total_count":         result.TotalCount,
		"total_amount":        result.TotalAmount,
		"status_breakdown":    result.StatusBreakdown,
		"source_normal_count": result.SourceNormalCount,
		"source_carpool_count":result.SourceCarpoolCount,
		"today_count":         result.TodayCount,
		"today_amount":        result.TodayAmount,
	})
}

// CancelOrderV2 取消订单V2 — 支持幂等键 + 取消原因枚举 + 审计记录
// @Summary PUT /api/v1/orders/{order_id}/cancel
// @Description 取消订单（幂等键防重提交，支持取消原因枚举，操作记录写入审计表）
// @Tags Orders
// @Param order_id path string true "订单编号"
// @Param idempotency_key formData string true "客户端生成UUID幂等键"
// @Param cancel_reason formData int true "取消原因 1-行程有变 2-等待太久 3-司机联系不上 4-价格过高 5-误下单 6-其他"
// @Param remark formData string false "备注"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/orders/{order_id}/cancel [put]
func CancelOrderV2(c *gin.Context) {
	var form request.CancelOrderV2Request
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}
	//
	//orderNo := c.Param("order_id")
	//if orderNo == "" {
	//	pkg.FailResponse(c, "订单编号不能为空")
	//	return
	//}
	uid := middleware.GetHeaderId(c)

	r, err := config.OrderClient.CancelOrder(c, &pbo.CancelOrderReq{
		OrderNo:        form.OrderNo,
		UserId:         int64(uid),
		IdempotencyKey: form.IdempotencyKey,
		CancelReason:   form.CancelReason,
	})
	if err != nil {
		pkg.FailResponse(c, "取消订单失败: "+err.Error())
		return
	}

	if !r.Success {
		c.JSON(200, gin.H{
			"code": r.Code,
			"msg":  r.Msg,
		})
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"msg":             r.Msg,
		"idempotency_key": form.IdempotencyKey,
	})
}

// InitiatePayment 发起支付
func InitiatePayment(c *gin.Context) {
	var form request.InitiatePaymentRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	uid := middleware.GetHeaderId(c)
	r, err := config.OrderClient.InitiatePayment(c, &pbo.InitiatePaymentReq{
		OrderNo: form.OrderNo,
		UserId:  int64(uid),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)

		return
	}
}

// DisputeReport 账单差异反馈（争议上报）
// POST /api/driver/dispute/report
// 司机在账目不平（里程/时长/费用计算等争议）时上报争议工单
func DisputeReport(c *gin.Context) {
	var form request.DisputeReportRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 从token中获取司机ID，确保只能为自己上报争议
	uid := middleware.GetHeaderId(c)

	r, err := config.OrderClient.DisputeReport(c, &pbo.DisputeReportReq{
		OrderNo:     form.OrderNo,
		DriverId:    int64(uid),
		DisputeType: form.DisputeType,
		Description: form.Description,
	})
	if err != nil {
		pkg.FailResponse(c, "争议上报失败: "+err.Error())
		return
	}

	if r.Code != 200 {
		pkg.FailResponse(c, r.Msg)
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"ticket_no":  r.TicketNo,
		"status":     r.Status,
		"msg":        r.Msg,
		"created_at": r.CreatedAt,
	})
}

// BillCheck 账单核对
// GET /api/user/bill/check
// 乘客通过订单号核对实际行驶情况与收费是否一致
func BillCheck(c *gin.Context) {
	var form request.BillCheckRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 从token中获取用户ID，确保用户只能核对自己的账单
	uid := middleware.GetHeaderId(c)

	r, err := config.OrderClient.BillCheck(c, &pbo.BillCheckReq{
		OrderNo: form.OrderNo,
		UserId:  int64(uid),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}

	pkg.SuccessResponse(c, r)
}

// RefundStatus 退款申请查询
// GET /api/user/refund/status
// 用户通过订单号查询退款申请的详细状态
// 请求参数：订单编号（Query参数 order_no）
// 返回：退款资料（退款金额、退款类型、退款原因、审核意见）、退款状态、原路返还方式
func RefundStatus(c *gin.Context) {
	var form request.RefundStatusRequest
	if err := c.ShouldBindQuery(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 从token中获取用户ID，确保用户只能查询自己的退款记录
	uid := middleware.GetHeaderId(c)

	r, err := config.OrderClient.GetRefundStatus(c, &pbo.GetRefundStatusReq{
		OrderNo: form.OrderNo,
		UserId:  int64(uid),
	})
	if err != nil {
		pkg.FailResponse(c, "查询退款状态失败: "+err.Error())
		return
	}

	if r.Code != 200 {
		pkg.FailResponse(c, r.Msg)
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"order_no":       r.OrderNo,
		"refund_amount":  r.RefundAmount,
		"refund_type":    r.RefundType,
		"refund_status":  r.RefundStatus,
		"refund_reason":  r.RefundReason,
		"refund_way":     r.RefundWay,
		"refund_time":    r.RefundTime,
		"review_comment": r.ReviewComment,
		"apply_time":     r.ApplyTime,
		"est_review_time": r.EstReviewTime,
		"cancel_reason":  r.CancelReason,
		"msg":            r.Msg,
	})
}

// DriverBillList 司机收益发票查询
// GET /api/driver/bill/list
// 司机查看每日/每周/每月交易记录和收益汇总
// 请求参数：日期范围类型（day/week/month）、起始日期、分页参数
// 返回：交易记录列表（订单号、金额、完成时间、结算状态）及收益汇总
func DriverBillList(c *gin.Context) {
	var form request.DriverBillListRequest
	if err := c.ShouldBindQuery(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 校验 date_range 参数
	validRanges := map[string]bool{"day": true, "week": true, "month": true}
	if !validRanges[form.DateRange] {
		pkg.FailResponse(c, "日期范围类型无效，请使用 day/week/month")
		return
	}

	// 从token中获取司机ID
	uid := middleware.GetHeaderId(c)

	// 默认分页
	if form.Page <= 0 {
		form.Page = 1
	}
	if form.PageSize <= 0 {
		form.PageSize = 20
	}
	if form.PageSize > 100 {
		form.PageSize = 100
	}

	r, err := config.OrderClient.DriverBillList(c, &pbo.DriverBillListReq{
		DriverId:  int64(uid),
		DateRange: form.DateRange,
		StartDate: form.StartDate,
		EndDate:   form.EndDate,
		Page:      form.Page,
		PageSize:  form.PageSize,
	})
	if err != nil {
		pkg.FailResponse(c, "查询收益发票失败: "+err.Error())
		return
	}

	if r.Code != 200 {
		pkg.FailResponse(c, r.Msg)
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"list":         r.List,
		"total":        r.Total,
		"total_income": r.TotalIncome,
		"total_fee":    r.TotalFee,
		"total_amount": r.TotalAmount,
		"page":         r.Page,
		"page_size":    r.PageSize,
		"msg":          r.Msg,
	})
}

// PurchaseTicket 购票预订
// POST /auth/order/purchase/ticket
// 用户在线预订车票（货车/顺风车），系统计算票价并生成支付链接
// 请求参数：出发地、目的地、发车时间、业务类型（货车/顺风车）、乘客信息
// 返回：订单编号、支付项目经费（票价）、预计到达时间
// 安全：支付链接通过SSL/TLS加密传输
func PurchaseTicket(c *gin.Context) {
	var form request.PurchaseTicketRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 校验业务类型
	if form.BizType != 1 && form.BizType != 2 {
		pkg.FailResponse(c, "业务类型无效（1-货车 2-顺风车）")
		return
	}

	// 校验票类型，默认单程
	if form.TicketType <= 0 {
		form.TicketType = 1
	}
	if form.TicketType != 1 && form.TicketType != 2 {
		pkg.FailResponse(c, "票类型无效（1-单程 2-往返）")
		return
	}

	// 校验发车时间不能是过去
	if form.DepartureTime <= time.Now().Unix() {
		pkg.FailResponse(c, "发车时间不能是过去时间")
		return
	}

	// 从token中获取用户ID
	uid := middleware.GetHeaderId(c)

	r, err := config.OrderClient.PurchaseTicket(c, &pbo.PurchaseTicketReq{
		StartAddress:  form.StartAddress,
		StartLng:      form.StartLng,
		StartLat:      form.StartLat,
		EndAddress:    form.EndAddress,
		EndLng:        form.EndLng,
		EndLat:        form.EndLat,
		DepartureTime: form.DepartureTime,
		BizType:       form.BizType,
		TicketType:    form.TicketType,
		PassengerInfo: form.PassengerInfo,
		UserId:        int64(uid),
	})
	if err != nil {
		pkg.FailResponse(c, "购票预订失败: "+err.Error())
		return
	}

	if r.Code != 200 {
		pkg.FailResponse(c, r.Msg)
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"order_no":         r.OrderNo,
		"ticket_no":        r.TicketNo,
		"ticket_price":     r.TicketPrice,
		"est_arrival_time": r.EstArrivalTime,
		"ticket_status":    r.TicketStatus,
		"pay_url":          r.PayUrl,
		"msg":              r.Msg,
	})
}

// ApplyRefund 退票申请
// POST /auth/order/apply/refund
// 用户提交退票请求，进入自动/人工审核流程
// 请求参数：订单编号、取消原因（如：个人计划改变、司机未按时到达等）
// 返回：申请提交结果、预计审核完成时间
func ApplyRefund(c *gin.Context) {
	var form request.ApplyRefundRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 从token中获取用户ID
	uid := middleware.GetHeaderId(c)

	r, err := config.OrderClient.ApplyRefund(c, &pbo.ApplyRefundReq{
		OrderNo:      form.OrderNo,
		UserId:       int64(uid),
		CancelReason: form.CancelReason,
		RefundReason: form.RefundReason,
	})
	if err != nil {
		pkg.FailResponse(c, "退票申请失败: "+err.Error())
		return
	}

	if r.Code != 200 {
		pkg.FailResponse(c, r.Msg)
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"refund_id":       r.RefundId,
		"refund_status":   r.RefundStatus,
		"est_review_time": r.EstReviewTime,
		"msg":             r.Msg,
	})
}

// UpdateTripStatus 行程状态更新
// PUT /auth/order/trip/status
// 司机上报行程阶段变化（前往中/载客中/已到达/行程结束）
// 后台可实时监控司机是否在载客途中，动态刷新订单状态
// 请求参数：订单编号、目标行程状态（1-前往中 2-载客中 3-已到达 4-行程结束）
// 返回：状态更新成功标志、当前行程状态、下一步操作指引
func UpdateTripStatus(c *gin.Context) {
	var form request.UpdateTripStatusRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 校验目标状态
	if form.TargetStatus < 1 || form.TargetStatus > 4 {
		pkg.FailResponse(c, "目标行程状态无效（1-前往中 2-载客中 3-已到达 4-行程结束）")
		return
	}

	// 从token中获取司机ID，确保只有司机本人可以更新行程状态
	uid := middleware.GetHeaderId(c)

	r, err := config.OrderClient.UpdateTripStatus(c, &pbo.UpdateTripStatusReq{
		OrderNo:      form.OrderNo,
		TargetStatus: form.TargetStatus,
		DriverId:     int64(uid),
	})
	if err != nil {
		pkg.FailResponse(c, "行程状态更新失败: "+err.Error())
		return
	}

	if r.Code != 200 {
		pkg.FailResponse(c, r.Msg)
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"success":        r.Success,
		"order_no":       r.OrderNo,
		"current_status": r.CurrentStatus,
		"next_action":    r.NextAction,
		"msg":            r.Msg,
	})
}

// 支付宝回调
func Notify(c *gin.Context) {
	err := c.Request.ParseForm()
	if err != nil {
		pkg.FailResponse(c, "回调失败")
		return
	}
	order_no := c.Request.FormValue("out_trade_no")
	trade_status := c.Request.FormValue("trade_status")
	fmt.Println("===========回调成功==============")
	fmt.Println(c.Request.PostForm)
	if order_no == "" {
		fmt.Println("订单号为空")
		return
	}
	if trade_status != "_SUCCESS" {
		fmt.Println("订单状态不正确")
		return
	}
	findOrder := models.Order{}
	total_amount := c.Request.FormValue("total_amount")
	err = findOrder.FindOrderDetails(config.DB, order_no)
	str := strconv.FormatFloat(findOrder.ActualPrice, 'f', -1, 64)
	if str != total_amount {
		fmt.Println("订单金额异常")
		return
	}
	findOrder.PayStatus = 2
	err = findOrder.UpOrder(config.DB)
	if err != nil {

	}
}
