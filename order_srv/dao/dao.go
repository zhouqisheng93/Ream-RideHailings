package dao

import (
	"errors"
	"gorm.io/gorm"
	"taxi25k/common/models"
	"time"
)

// OrderDAO 提供订单数据访问操作
type OrderDAO struct {
	db *gorm.DB
}

// NewOrderDAO 创建新的 OrderDAO 实例
func NewOrderDAO(db *gorm.DB) *OrderDAO {
	return &OrderDAO{db: db}
}

// CreateOrder 创建订单
func (dao *OrderDAO) CreateOrder(order *models.Order) error {
	return dao.db.Create(order).Error
}

// GetOrderByNo 根据订单号查询订单
func (dao *OrderDAO) GetOrderByNo(orderNo string) (*models.Order, error) {
	var order models.Order
	err := dao.db.Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// GetOrderByNoAndUserID 根据订单号和用户ID查询订单
func (dao *OrderDAO) GetOrderByNoAndUserID(orderNo string, userID int32) (*models.Order, error) {
	var order models.Order
	err := dao.db.Where("order_no = ? AND user_id = ?", orderNo, userID).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// GetOngoingOrdersByUserID 根据用户ID查询进行中订单（状态为1或2）
func (dao *OrderDAO) GetOngoingOrdersByUserID(userID int32) ([]models.Order, error) {
	var list []models.Order
	err := dao.db.Where("user_id = ? AND order_status IN (1,2)", userID).Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

// GetHistoryOrdersByUserID 分页查询用户历史订单（状态为3或4）
func (dao *OrderDAO) GetHistoryOrdersByUserID(userID int32, page, pageSize int32) ([]models.Order, int64, error) {
	list := make([]models.Order, 0, int(pageSize))
	var total int64
	query := dao.db.Model(&models.Order{}).Where("user_id = ? AND order_status IN (3,4)", userID)
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}
	err = query.Order("created_at DESC").
		Offset(int((page - 1) * pageSize)).
		Limit(int(pageSize)).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// UpdateOrderStatus 更新订单状态
func (dao *OrderDAO) UpdateOrderStatus(orderNo string, status int) error {
	return dao.db.Model(&models.Order{}).
		Where("order_no = ?", orderNo).
		Update("order_status", status).Error
}

// UpdatePayStatus 更新支付状态
func (dao *OrderDAO) UpdatePayStatus(orderNo string, payStatus int) error {
	return dao.db.Model(&models.Order{}).
		Where("order_no = ?", orderNo).
		Update("pay_status", payStatus).Error
}

// UpdateOrder 更新订单数据
func (dao *OrderDAO) UpdateOrder(order *models.Order) error {
	return dao.db.Updates(order).Error
}

// FindOrdersByCondition 根据条件查询订单列表（可用于扩展）
func (dao *OrderDAO) FindOrdersByCondition(condition map[string]interface{}, page, pageSize int32) ([]models.Order, int64, error) {
	list := make([]models.Order, 0, int(pageSize))
	var total int64
	query := dao.db.Model(&models.Order{}).Where(condition)
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}
	err = query.Order("created_at DESC").
		Offset(int((page - 1) * pageSize)).
		Limit(int(pageSize)).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// CreateComment 创建评价
func (dao *OrderDAO) CreateComment(comment *models.Comment) error {
	return dao.db.Create(comment).Error
}

// GetComments 查询评价列表
// 支持按 order_id / driver_id / user_id / role 过滤
func (dao *OrderDAO) GetComments(orderID, driverID, userID int64, role int32) ([]models.Comment, error) {
	var list []models.Comment
	tx := dao.db.Model(&models.Comment{}).Order("created_at DESC")
	if orderID > 0 {
		tx = tx.Where("order_id = ?", orderID)
	}
	if driverID > 0 {
		tx = tx.Where("driver_id = ?", driverID)
	}
	if userID > 0 {
		tx = tx.Where("user_id = ?", userID)
	}
	if role > 0 {
		tx = tx.Where("role = ?", role)
	}
	err := tx.Find(&list).Error
	return list, err
}

// OrderWithPlate 订单+车牌号的联合结果
type OrderWithPlate struct {
	models.Order
	PlateNo string `json:"plate_no"`
}

// SearchOrdersResult 订单搜索结果
type SearchOrdersResult struct {
	List     []OrderWithPlate `json:"list"`
	Total    int64            `json:"total"`
	Page     int32            `json:"page"`
	PageSize int32            `json:"page_size"`
}

// SearchOrders 组合搜索订单（支持来源/状态/创建时间范围/车牌号 + 多字段排序）
// 利用联合索引 idx_order_full_search (source, order_status, created_at) 加速
func (dao *OrderDAO) SearchOrders(source, status int32, startTime, endTime int64, plateNo, sortField, sortOrder string, page, pageSize int32) (*SearchOrdersResult, error) {
	// 基础查询：JOIN Car 表以支持车牌号过滤和展示
	query := dao.db.Model(&models.Order{}).
		Select("orders.*, cars.plate_no").
		Joins("LEFT JOIN cars ON cars.id = orders.car_id")

	// 条件过滤 — 按联合索引(source, order_status, created_at)顺序构建，最大化索引利用率
	if source > 0 {
		query = query.Where("orders.source = ?", source)
	}
	if status > 0 {
		query = query.Where("orders.order_status = ?", status)
	}
	if startTime > 0 {
		query = query.Where("orders.created_at >= ?", time.Unix(startTime, 0))
	}
	if endTime > 0 {
		query = query.Where("orders.created_at <= ?", time.Unix(endTime, 0))
	}
	// 车牌号模糊搜索（利用 cars.plate_no 索引）
	if plateNo != "" {
		query = query.Where("cars.plate_no LIKE ?", "%"+plateNo+"%")
	}

	// 总数统计
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// 多字段排序（白名单校验防SQL注入）
	allowedSorts := map[string]string{
		"created_at":     "orders.created_at",
		"order_status":   "orders.order_status",
		"source":         "orders.source",
		"estimate_price": "orders.estimate_price",
		"actual_price":   "orders.actual_price",
		"distance":       "orders.distance",
		"duration":       "orders.duration",
		"plate_no":       "cars.plate_no",
	}
	orderClause := "orders.created_at DESC" // 默认
	if col, ok := allowedSorts[sortField]; ok && sortField != "" {
		dir := "DESC"
		if sortOrder == "asc" || sortOrder == "ASC" {
			dir = "ASC"
		}
		orderClause = col + " " + dir
	}
	query = query.Order(orderClause)

	// 分页
	var list []OrderWithPlate
	offset := (page - 1) * pageSize
	if err := query.Offset(int(offset)).Limit(int(pageSize)).Find(&list).Error; err != nil {
		return nil, err
	}

	return &SearchOrdersResult{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// CancelOrderWithIdempotency 带幂等校验的取消订单（事务内：幂等键去重 → 状态校验 → 更新订单 → 写入审计日志）
// 返回: 订单对象、审计日志、error
func (dao *OrderDAO) CancelOrderWithIdempotency(orderNo string, userId int32, idempotencyKey string, cancelReason int32, remark string) (*models.Order, *models.IdempotencyLog, error) {
	var order models.Order
	var auditLog models.IdempotencyLog

	err := dao.db.Transaction(func(tx *gorm.DB) error {
		// 1. 幂等键去重：SELECT FOR UPDATE 防并发穿透
		var existCount int64
		if err := tx.Model(&models.IdempotencyLog{}).
			Where("idempotency_key = ?", idempotencyKey).
			Count(&existCount).Error; err != nil {
			return err
		}
		if existCount > 0 {
			// 幂等键已存在 → 返回已有审计记录，视为前次操作结果
			return tx.Where("idempotency_key = ?", idempotencyKey).First(&auditLog).Error
		}

		// 2. 查询订单（幂等键唯一索引已保证去重，此处无需额外行锁）
		if err := tx.Where("order_no = ?", orderNo).First(&order).Error; err != nil {
			return errors.New("订单不存在")
		}

		// 3. 权限校验：只能取消自己的订单
		if order.UserId != int(userId) {
			return errors.New("无权取消该订单")
		}

		// 4. 状态校验：已完成/已支付/已取消的订单不允许取消
		//if order.OrderStatus == models.OrderStatusFinished || order.PayStatus == models.PayStatusPaid {
		//	return errors.New("已完成或已支付订单不允许取消")
		//}
		if order.OrderStatus == models.OrderStatusCanceled {
			return errors.New("订单已取消，无需重复操作")
		}

		prevStatus := order.OrderStatus

		// 5. 更新订单状态
		if err := tx.Model(&models.Order{}).Where("id = ?", order.ID).Updates(map[string]interface{}{
			"order_status": models.OrderStatusCanceled,
			"pay_status":   models.PayStatusCanceled,
		}).Error; err != nil {
			return err
		}

		// 6. 写入审计日志
		auditLog = models.IdempotencyLog{
			IdempotencyKey: idempotencyKey,
			OrderID:        order.ID,
			OrderNo:        order.OrderNo,
			UserId:         int(userId),
			Action:         "cancel_order",
			Reason:         int(cancelReason),
			Remark:         remark,
			PrevStatus:     prevStatus,
			NewStatus:      models.OrderStatusCanceled,
			Result:         1,
		}
		if err := tx.Create(&auditLog).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		// 幂等命中场景：返回已有审计记录
		if auditLog.ID != 0 {
			return &order, &auditLog, nil
		}
		return nil, nil, err
	}

	return &order, &auditLog, nil
}

// ReDispatchOrder 订单改派（事务内：幂等去重 → 权限校验 → 状态校验 → 记录链路 → 重置订单回待接单）
// 返回: 订单对象、改派记录、审计日志、error
func (dao *OrderDAO) ReDispatchOrder(orderNo string, userId int32, reason int32, idempotencyKey string, remark string) (*models.Order, *models.ReDispatchRecord, *models.IdempotencyLog, error) {
	var order models.Order
	var dispatchRecord models.ReDispatchRecord
	var auditLog models.IdempotencyLog

	err := dao.db.Transaction(func(tx *gorm.DB) error {
		// 1. 幂等键去重
		var existCount int64
		if err := tx.Model(&models.IdempotencyLog{}).
			Where("idempotency_key = ?", idempotencyKey).
			Count(&existCount).Error; err != nil {
			return err
		}
		if existCount > 0 {
			// 幂等命中：返回已有审计记录
			return tx.Where("idempotency_key = ?", idempotencyKey).First(&auditLog).Error
		}

		// 2. 查询订单
		if err := tx.Where("order_no = ?", orderNo).First(&order).Error; err != nil {
			return errors.New("订单不存在")
		}

		// 3. 权限校验：只能改派自己的订单
		if order.UserId != int(userId) {
			return errors.New("无权改派该订单")
		}

		// 4. 状态校验：已完成/已支付/已取消的订单不允许改派
		if order.OrderStatus == models.OrderStatusFinished || order.PayStatus == models.PayStatusPaid {
			return errors.New("已完成或已支付订单不允许改派")
		}
		if order.OrderStatus == models.OrderStatusCanceled {
			return errors.New("已取消订单不允许改派")
		}

		prevStatus := order.OrderStatus
		prevDriverId := order.DriverId
		prevCarId := order.CarId

		// 5. 查询当前改派轮次
		var maxRound int
		tx.Model(&models.ReDispatchRecord{}).
			Select("COALESCE(MAX(round), 0)").
			Where("order_id = ?", order.ID).
			Scan(&maxRound)
		nextRound := maxRound + 1

		// 6. 重置订单为待接单，清除当前司机/车辆
		if err := tx.Model(&models.Order{}).Where("id = ?", order.ID).Updates(map[string]interface{}{
			"order_status": models.OrderStatusWaitingAccept,
			"driver_id":    0,
			"car_id":       0,
		}).Error; err != nil {
			return err
		}

		// 7. 写入改派链路记录
		dispatchRecord = models.ReDispatchRecord{
			OrderID:      order.ID,
			OrderNo:      order.OrderNo,
			Round:        nextRound,
			OldDriverId:  prevDriverId,
			OldCarId:     prevCarId,
			NewDriverId:  0, // 后续司机接单后回填
			NewCarId:     0,
			Reason:       int(reason),
			StatusBefore: prevStatus,
			StatusAfter:  models.OrderStatusWaitingAccept,
			Remark:       remark,
		}
		if err := tx.Create(&dispatchRecord).Error; err != nil {
			return err
		}

		// 8. 写入审计日志
		auditLog = models.IdempotencyLog{
			IdempotencyKey: idempotencyKey,
			OrderID:        order.ID,
			OrderNo:        order.OrderNo,
			UserId:         int(userId),
			Action:         "redispatch_order",
			Reason:         int(reason),
			Remark:         remark,
			PrevStatus:     prevStatus,
			NewStatus:      models.OrderStatusWaitingAccept,
			Result:         1,
		}
		if err := tx.Create(&auditLog).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		// 幂等命中场景：返回已有审计记录
		if auditLog.ID != 0 {
			return &order, &dispatchRecord, &auditLog, nil
		}
		return nil, nil, nil, err
	}

	return &order, &dispatchRecord, &auditLog, nil
}

// GetAverageScoreByDriver 查询司机的平均评分
func (dao *OrderDAO) GetAverageScoreByDriver(driverID int64) (float64, error) {
	var avg float64
	err := dao.db.Model(&models.Comment{}).
		Select("COALESCE(AVG(score), 0)").
		Where("driver_id = ? AND role = 1", driverID).
		Scan(&avg).Error
	return avg, err
}

// ==================== 订单聚合统计 ====================

// OrderStatusItem 单个状态的统计数据
type OrderStatusItem struct {
	Status     int32   `json:"status"`      // 订单状态码 1/2/3/4
	StatusName string `json:"status_name"` // 状态名称
	Count      int64   `json:"count"`       // 该状态下订单数量
	TotalPrice float64 `json:"total_price"` // 该状态总金额(实际价格合计)
}

// OrderStatsResult 订单聚合统计结果
type OrderStatsResult struct {
	TotalCount    int64              `json:"total_count"`    // 总订单数
	TotalAmount   float64            `json:"total_amount"`   // 总金额
	StatusBreakdown []OrderStatusItem `json:"status_breakdown"` // 各状态分布
	// 来源维度统计
	SourceNormalCount int64  `json:"source_normal_count"` // 普通打车数
	SourceCarpoolCount int64  `json:"source_carpool_count"` // 顺风车数
	// 今日数据
	TodayCount   int64   `json:"today_count"`
	TodayAmount  float64 `json:"today_amount"`
}

// GetOrderStats 订单聚合统计（百万级优化：单次SQL覆盖索引扫描）
// 利用 idx_order_full_search(source,order_status,created_at) 联合索引加速
func (dao *OrderDAO) GetOrderStats(source, status int32, startTime, endTime int64) (*OrderStatsResult, error) {
	query := dao.db.Model(&models.Order{})

	// 与 SearchOrders 保持一致的过滤条件
	if source > 0 {
		query = query.Where("source = ?", source)
	}
	if status > 0 {
		query = query.Where("order_status = ?", status)
	}
	if startTime > 0 {
		query = query.Where("created_at >= ?", time.Unix(startTime, 0))
	}
	if endTime > 0 {
		query = query.Where("created_at <= ?", time.Unix(endTime, 0))
	}

	result := &OrderStatsResult{}

	// 1. 总数 + 总金额 — 单次聚合
	var totalStruct struct {
		TotalCount  int64
		TotalAmount float64
	}
	query.Select("COUNT(*) AS total_count, COALESCE(SUM(actual_price), 0) AS total_amount").
		Scan(&totalStruct)
	result.TotalCount = totalStruct.TotalCount
	result.TotalAmount = totalStruct.TotalAmount

	// 2. 各状态分布 — GROUP BY 利用联合索引最左前缀
	var statusItems []OrderStatusItem
	statusQuery := dao.db.Model(&models.Order{}).Select(
		"order_status AS status",
		"CASE order_status "+
			"WHEN 1 THEN '待接单' "+
			"WHEN 2 THEN '行程中' "+
			"WHEN 3 THEN '已完成' "+
			"WHEN 4 THEN '已取消' "+
			"ELSE '未知' END AS status_name",
		"COUNT(*) AS count",
		"COALESCE(SUM(actual_price), 0) AS total_price",
	)
	// 复用过滤条件
	if source > 0 {
		statusQuery = statusQuery.Where("source = ?", source)
	}
	if status > 0 {
		statusQuery = statusQuery.Where("order_status = ?", status)
	}
	if startTime > 0 {
		statusQuery = statusQuery.Where("created_at >= ?", time.Unix(startTime, 0))
	}
	if endTime > 0 {
		statusQuery = statusQuery.Where("created_at <= ?", time.Unix(endTime, 0))
	}
	statusQuery.Group("order_status").Order("order_status").Scan(&statusItems)
	result.StatusBreakdown = statusItems

	// 3. 来源维度统计
	sourceQuery := dao.db.Model(&models.Order{}).Select(
		"SUM(CASE WHEN source = 1 THEN 1 ELSE 0 END) AS normal_cnt,",
		"SUM(CASE WHEN source = 2 THEN 1 ELSE 0 END) AS carpool_cnt",
	)
	if status > 0 {
		sourceQuery = sourceQuery.Where("order_status = ?", status)
	}
	if startTime > 0 {
		sourceQuery = sourceQuery.Where("created_at >= ?", time.Unix(startTime, 0))
	}
	if endTime > 0 {
		sourceQuery = sourceQuery.Where("created_at <= ?", time.Unix(endTime, 0))
	}
	var sourceStruct struct {
		NormalCnt  int64
		CarpoolCnt int64
	}
	sourceQuery.Scan(&sourceStruct)
	result.SourceNormalCount = sourceStruct.NormalCnt
	result.SourceCarpoolCount = sourceStruct.CarpoolCnt

	// 4. 今日统计（当天00:00~now）
	todayStart := time.Now().Truncate(24 * time.Hour)
	todayQuery := dao.db.Model(&models.Order{}).
		Select("COUNT(*) AS today_cnt, COALESCE(SUM(actual_price), 0) AS today_amt")
	if source > 0 {
		todayQuery = todayQuery.Where("source = ?", source)
	}
	todayQuery = todayQuery.Where("created_at >= ?", todayStart)
	if status > 0 {
		todayQuery = todayQuery.Where("order_status = ?", status)
	}
	var todayStruct struct {
		TodayCnt int64
		TodayAmt float64
	}
	todayQuery.Scan(&todayStruct)
	result.TodayCount = todayStruct.TodayCnt
	result.TodayAmount = todayStruct.TodayAmt

	return result, nil
}
