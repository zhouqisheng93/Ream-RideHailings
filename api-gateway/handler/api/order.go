package api

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"strconv"
	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/middleware"
	"taxi25k/common/models"
	"taxi25k/common/pkg"
	pbo "taxi25k/common/proto/order"
	"taxi25k/order_srv/dao"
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

	// 2. 调用 order-srv 的 gRPC 接口
	resp, err := config.OrderClient.TripPublish(c, &pbo.TripPublishRequest{
		UserId:        int64(form.UserId),
		DepartureTime: form.DepartureTime,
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

// GetCommentStats 评价统计（评分分布、标签统计、平均分）
// @Summary POST /auth/order/comment/stats — 评价统计数据
func GetCommentStats(c *gin.Context) {
	var form request.GetCommentsRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 评分分布（1-5星各有多少条）
	type ScoreDist struct {
		Score1 int64 `json:"score_1"`
		Score2 int64 `json:"score_2"`
		Score3 int64 `json:"score_3"`
		Score4 int64 `json:"score_4"`
		Score5 int64 `json:"score_5"`
	}
	var dist ScoreDist
	tx := config.DB.Model(&models.Comment{}).Where("status = 1")
	if form.DriverID > 0 {
		tx = tx.Where("driver_id = ?", form.DriverID)
	}
	if form.UserID > 0 {
		tx = tx.Where("user_id = ?", form.UserID)
	}
	if form.Role > 0 {
		tx = tx.Where("role = ?", form.Role)
	}

	tx.Select(`
		SUM(CASE WHEN score = 1 THEN 1 ELSE 0 END) as score_1,
		SUM(CASE WHEN score = 2 THEN 1 ELSE 0 END) as score_2,
		SUM(CASE WHEN score = 3 THEN 1 ELSE 0 END) as score_3,
		SUM(CASE WHEN score = 4 THEN 1 ELSE 0 END) as score_4,
		SUM(CASE WHEN score = 5 THEN 1 ELSE 0 END) as score_5
	`).Scan(&dist)

	// 总评价数
	var totalCount int64
	config.DB.Model(&models.Comment{}).Where("status = 1").Count(&totalCount)

	// 平均评分
	var avgScore float64
	config.DB.Model(&models.Comment{}).Where("status = 1").
		Select("COALESCE(AVG(score), 0)").Scan(&avgScore)

	// 近7天评价趋势
	type DayStat struct {
		Date  string `json:"date"`
		Count int64  `json:"count"`
		Avg   float64 `json:"avg"`
	}
	var dayStats []DayStat
	sevenDaysAgo := time.Now().AddDate(0, 0, -7).Format("2006-01-02")
	config.DB.Model(&models.Comment{}).
		Select("DATE(created_at) as date, COUNT(*) as count, ROUND(AVG(score), 1) as avg").
		Where("status = 1 AND created_at >= ?", sevenDaysAgo).
		Group("DATE(created_at)").
		Order("date ASC").
		Scan(&dayStats)

	pkg.SuccessResponse(c, gin.H{
		"total_count":      totalCount,
		"avg_score":        fmt.Sprintf("%.1f", avgScore),
		"score_dist":       dist,
		"seven_day_trend":  dayStats,
	})
}

// GetTrackingStats 追踪数据统计（今日轨迹数、活跃司机、里程等）
// @Summary POST /auth/api/v1/tracking/stats — 追踪数据统计
func GetTrackingStats(c *gin.Context) {
	var form request.GetTrackRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 今日轨迹上报总数
	todayStart := time.Now().Format("2006-01-02") + " 00:00:00"
	var todayCount int64
	config.DB.Model(&models.TrackingRecord{}).
		Where("report_time >= UNIX_TIMESTAMP(?) * 1000", todayStart).
		Count(&todayCount)

	// 今日活跃司机数
	var todayActiveDrivers int64
	config.DB.Model(&models.TrackingRecord{}).
		Where("report_time >= UNIX_TIMESTAMP(?) * 1000", todayStart).
		Distinct("driver_id").
		Count(&todayActiveDrivers)

	// 总轨迹记录数
	var totalRecords int64
	config.DB.Model(&models.TrackingRecord{}).Count(&totalRecords)

	// 近24小时按小时统计上报量
	type HourStat struct {
		Hour  string `json:"hour"`
		Count int64  `json:"count"`
	}
	var hourStats []HourStat
	oneDayAgo := time.Now().Add(-24 * time.Hour).UnixMilli()
	rows, err := config.DB.Model(&models.TrackingRecord{}).
		Select("DATE_FORMAT(FROM_UNIXTIME(report_time/1000), '%H:00') as hour, COUNT(*) as count").
		Where("report_time >= ?", oneDayAgo).
		Group("DATE_FORMAT(FROM_UNIXTIME(report_time/1000), '%H:00')").
		Order("hour ASC").
		Rows()
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var hs HourStat
			rows.Scan(&hs.Hour, &hs.Count)
			hourStats = append(hourStats, hs)
		}
	}

	// 最近10条轨迹记录
	var recentRecords []models.TrackingRecord
	config.DB.Order("report_time DESC").Limit(10).Find(&recentRecords)

	type RecentTrack struct {
		DriverId   int     `json:"driver_id"`
		Longitude  float64 `json:"longitude"`
		Latitude   float64 `json:"latitude"`
		Speed      float64 `json:"speed"`
		ReportTime string  `json:"report_time"`
	}
	var recents []RecentTrack
	for _, r := range recentRecords {
		recents = append(recents, RecentTrack{
			DriverId:   r.DriverId,
			Longitude:  r.Longitude,
			Latitude:   r.Latitude,
			Speed:      r.Speed,
			ReportTime: time.UnixMilli(r.ReportTime).Format("2006-01-02 15:04:05"),
		})
	}

	pkg.SuccessResponse(c, gin.H{
		"today_count":         todayCount,
		"today_active_drivers": todayActiveDrivers,
		"total_records":       totalRecords,
		"hour_stats":          hourStats,
		"recent_tracks":       recents,
	})
}

// GetCommentList 获取评价列表（前端展示用，包含用户信息）
// @Summary POST /auth/order/comment/list — 评价列表
func GetCommentList(c *gin.Context) {
	var form request.GetCommentsRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	page := form.Page
	if page <= 0 {
		page = 1
	}
	pageSize := form.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	var list []models.Comment
	var total int64
	tx := config.DB.Model(&models.Comment{}).Where("status = 1")
	if form.DriverID > 0 {
		tx = tx.Where("driver_id = ?", form.DriverID)
	}
	if form.UserID > 0 {
		tx = tx.Where("user_id = ?", form.UserID)
	}
	if form.Role > 0 {
		tx = tx.Where("role = ?", form.Role)
	}

	tx.Count(&total)
	offset := (page - 1) * pageSize
	tx.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&list)

	type CommentItem struct {
		ID        uint   `json:"id"`
		OrderNo   string `json:"order_no"`
		UserID    int    `json:"user_id"`
		UserName  string `json:"user_name"`
		DriverID  int    `json:"driver_id"`
		Role      int    `json:"role"`
		Score     int    `json:"score"`
		Content   string `json:"content"`
		Tags      string `json:"tags"`
		CreatedAt string `json:"created_at"`
	}

	var items []CommentItem
	for _, c := range list {
		item := CommentItem{
			ID:        c.ID,
			OrderNo:   c.OrderNo,
			UserID:    c.UserID,
			DriverID:  c.DriverID,
			Role:      c.Role,
			Score:     c.Score,
			Content:   c.Content,
			Tags:      c.Tags,
			CreatedAt: c.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		// 查用户名
		var user models.User
		if err := config.DB.Where("id = ?", c.UserID).First(&user).Error; err == nil {
			item.UserName = user.NickName
		}
		items = append(items, item)
	}

	pkg.SuccessResponse(c, gin.H{
		"list":      items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}
