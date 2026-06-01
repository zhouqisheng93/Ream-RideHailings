package dao

import (
	"gorm.io/gorm"
	"taxi25k/common/models"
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
	var list []models.Order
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
	var list []models.Order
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

// GetAverageScoreByDriver 查询司机的平均评分
func (dao *OrderDAO) GetAverageScoreByDriver(driverID int64) (float64, error) {
	var avg float64
	err := dao.db.Model(&models.Comment{}).
		Select("COALESCE(AVG(score), 0)").
		Where("driver_id = ? AND role = 1", driverID).
		Scan(&avg).Error
	return avg, err
}
