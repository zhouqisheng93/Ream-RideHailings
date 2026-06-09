package models

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

const (
	// 分销层级
	TwoLevelLevelFirst  = 1 // 一级分销（直接推广）
	TwoLevelLevelSecond = 2 // 二级分销（间接推广）

	// 关系状态
	TwoLevelRelationStatusActive   = 1 // 有效
	TwoLevelRelationStatusInactive = 2 // 失效

	// 佣金状态
	CommissionStatusPending   = 1 // 待结算
	CommissionStatusSettled   = 2 // 已结算
	CommissionStatusWithdrawn = 3 // 已提现
	CommissionStatusCanceled  = 4 // 已取消

	// 提现最低金额（单位：元）
	WithdrawMinAmount = 50.0

	// 提现状态
	WithdrawStatusPending  = 1 // 待审核
	WithdrawStatusApproved = 2 // 审核通过
	WithdrawStatusRejected = 3 // 审核驳回
	WithdrawStatusDone     = 4 // 已打款
)

// TwoLevelRelation 分销关系表（记录用户之间的推广绑定关系）
// 一级：A邀请B，A为inviter_id，B为invitee_id，level=1
// 二级：B邀请C，A为inviter_id，C为invitee_id，level=2
type TwoLevelRelation struct {
	gorm.Model
	InviterID uint `gorm:"column:inviter_id;type:bigint unsigned;not null;index;comment:推广人ID（获得佣金方）"`
	InviteeID uint `gorm:"column:invitee_id;type:bigint unsigned;not null;unique;comment:被推广人ID（下单方）"`
	Level     int  `gorm:"column:level;type:tinyint;not null;default:1;comment:分销层级 1-一级 2-二级"`
	Status    int  `gorm:"column:status;type:tinyint;not null;default:1;comment:状态 1-有效 2-失效"`
	Remark    string `gorm:"column:remark;type:varchar(255);comment:备注"`
}

func (TwoLevelRelation) TableName() string {
	return "two_level_relations"
}

// TwoLevelCommission 分销佣金记录表（记录订单产生的佣金）
type TwoLevelCommission struct {
	gorm.Model
	RelationID        uint    `gorm:"column:relation_id;type:bigint unsigned;not null;index;comment:关联的分销关系ID"`
	OrderID           uint    `gorm:"column:order_id;type:bigint unsigned;not null;index;comment:关联订单ID"`
	OrderNo           string  `gorm:"column:order_no;type:varchar(100);comment:订单编号"`
	InviterID         uint    `gorm:"column:inviter_id;type:bigint unsigned;not null;index;comment:获得佣金的用户ID"`
	InviteeID         uint    `gorm:"column:invitee_id;type:bigint unsigned;not null;comment:下单用户ID（被推广人）"`
	Level             int     `gorm:"column:level;type:tinyint;not null;comment:佣金层级 1-一级 2-二级"`
	OrderAmount       float64 `gorm:"column:order_amount;type:decimal(10,2);default:0;comment:订单金额"`
	CommissionAmount  float64 `gorm:"column:commission_amount;type:decimal(10,2);default:0;comment:佣金金额"`
	CommissionRate    float64 `gorm:"column:commission_rate;type:decimal(5,2);default:0;comment:佣金比例(%)"`
	Status            int     `gorm:"column:status;type:tinyint;not null;default:1;comment:状态 1-待结算 2-已结算 3-已提现 4-已取消"`
	SettledAt         *int64  `gorm:"column:settled_at;type:bigint;comment:结算时间(Unix时间戳)"`
	Remark            string  `gorm:"column:remark;type:varchar(255);comment:备注"`
}

func (TwoLevelCommission) TableName() string {
	return "two_level_commissions"
}

// 以下为业务方法

// CreateRelation 创建分销关系
func (r *TwoLevelRelation) CreateRelation(db *gorm.DB) error {
	return db.Debug().Create(r).Error
}

// FindByInvitee 根据被推广人查询关系
func (r *TwoLevelRelation) FindByInvitee(db *gorm.DB, inviteeID uint) error {
	return db.Debug().Where("invitee_id = ? AND status = ?", inviteeID, TwoLevelRelationStatusActive).First(r).Error
}

// FindInviteesByInviter 查询推广人的所有下级
func (r *TwoLevelRelation) FindInviteesByInviter(db *gorm.DB, inviterID uint, level int) ([]TwoLevelRelation, error) {
	var list []TwoLevelRelation
	tx := db.Debug().Model(&TwoLevelRelation{}).Where("inviter_id = ? AND status = ?", inviterID, TwoLevelRelationStatusActive)
	if level > 0 {
		tx = tx.Where("level = ?", level)
	}
	err := tx.Find(&list).Error
	return list, err
}

// InvalidateRelation 失效关系
func (r *TwoLevelRelation) InvalidateRelation(db *gorm.DB, id uint) error {
	return db.Debug().Model(&TwoLevelRelation{}).Where("id = ?", id).Update("status", TwoLevelRelationStatusInactive).Error
}

// CreateCommission 创建佣金记录
func (c *TwoLevelCommission) CreateCommission(db *gorm.DB) error {
	return db.Debug().Create(c).Error
}

// SettleCommission 结算佣金
func (c *TwoLevelCommission) SettleCommission(db *gorm.DB, id uint, settledAt int64) error {
	return db.Debug().Model(&TwoLevelCommission{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":     CommissionStatusSettled,
		"settled_at": settledAt,
	}).Error
}

// FindCommissionsByInviter 查询推广人的佣金记录
func (c *TwoLevelCommission) FindCommissionsByInviter(db *gorm.DB, inviterID uint, status int) ([]TwoLevelCommission, error) {
	var list []TwoLevelCommission
	tx := db.Debug().Model(&TwoLevelCommission{}).Where("inviter_id = ?", inviterID)
	if status > 0 {
		tx = tx.Where("status = ?", status)
	}
	err := tx.Order("created_at DESC").Find(&list).Error
	return list, err
}

// SumCommissionByInviter 统计推广人佣金总额
func (c *TwoLevelCommission) SumCommissionByInviter(db *gorm.DB, inviterID uint, status int) (float64, error) {
	var total float64
	tx := db.Debug().Model(&TwoLevelCommission{}).Select("COALESCE(SUM(commission_amount), 0)").Where("inviter_id = ?", inviterID)
	if status > 0 {
		tx = tx.Where("status = ?", status)
	}
	err := tx.Scan(&total).Error
	return total, err
}

// TwoLevelWithdraw 提现记录表
type TwoLevelWithdraw struct {
	gorm.Model
	UserID  uint    `gorm:"column:user_id;type:bigint unsigned;not null;index;comment:提现用户ID"`
	Amount  float64 `gorm:"column:amount;type:decimal(10,2);not null;comment:提现金额"`
	Status  int     `gorm:"column:status;type:tinyint;not null;default:1;comment:状态 1-待审核 2-审核通过 3-审核驳回 4-已打款"`
	Remark  string  `gorm:"column:remark;type:varchar(255);comment:备注"`
	ApproveAt *int64 `gorm:"column:approve_at;type:bigint;comment:审核时间(Unix时间戳)"`
	DoneAt    *int64 `gorm:"column:done_at;type:bigint;comment:打款时间(Unix时间戳)"`
}

func (TwoLevelWithdraw) TableName() string {
	return "two_level_withdraws"
}

// RequestWithdraw 发起提现（含最低金额校验和可用余额校验，需在事务中调用）
func (w *TwoLevelWithdraw) RequestWithdraw(tx *gorm.DB, userID uint, amount float64) error {
	if amount < WithdrawMinAmount {
		return fmt.Errorf("提现金额不能低于 %.2f 元", WithdrawMinAmount)
	}

	// 查询已结算但未提现的佣金总额
	var settledTotal float64
	err := tx.Model(&TwoLevelCommission{}).
		Select("COALESCE(SUM(commission_amount), 0)").
		Where("inviter_id = ? AND status = ?", userID, CommissionStatusSettled).
		Scan(&settledTotal).Error
	if err != nil {
		return err
	}

	if amount > settledTotal {
		return fmt.Errorf("可用余额不足，当前可提现余额为 %.2f 元", settledTotal)
	}

	w.UserID = userID
	w.Amount = amount
	w.Status = WithdrawStatusPending

	return tx.Create(w).Error
}

// ApproveWithdraw 审核通过提现申请
func (w *TwoLevelWithdraw) ApproveWithdraw(tx *gorm.DB, id uint, approveAt int64) error {
	return tx.Model(&TwoLevelWithdraw{}).Where("id = ? AND status = ?", id, WithdrawStatusPending).Updates(map[string]interface{}{
		"status":     WithdrawStatusApproved,
		"approve_at": approveAt,
	}).Error
}

// RejectWithdraw 驳回提现申请
func (w *TwoLevelWithdraw) RejectWithdraw(tx *gorm.DB, id uint, remark string) error {
	return tx.Model(&TwoLevelWithdraw{}).Where("id = ? AND status = ?", id, WithdrawStatusPending).Updates(map[string]interface{}{
		"status": WithdrawStatusRejected,
		"remark": remark,
	}).Error
}

// CompleteWithdraw 完成打款（更新佣金记录为已提现）
func (w *TwoLevelWithdraw) CompleteWithdraw(tx *gorm.DB, id uint, doneAt int64) error {
	// 查询提现记录
	var withdraw TwoLevelWithdraw
	if err := tx.First(&withdraw, id).Error; err != nil {
		return err
	}
	if withdraw.Status != WithdrawStatusApproved {
		return errors.New("提现记录状态不是审核通过，无法打款")
	}

	// 更新提现记录状态
	if err := tx.Model(&TwoLevelWithdraw{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":  WithdrawStatusDone,
		"done_at": doneAt,
	}).Error; err != nil {
		return err
	}

	// 将该用户已结算佣金标记为已提现
	return tx.Model(&TwoLevelCommission{}).
		Where("inviter_id = ? AND status = ?", withdraw.UserID, CommissionStatusSettled).
		Update("status", CommissionStatusWithdrawn).Error
}

// FindWithdrawsByUser 查询用户的提现记录
func (w *TwoLevelWithdraw) FindWithdrawsByUser(db *gorm.DB, userID uint) ([]TwoLevelWithdraw, error) {
	var list []TwoLevelWithdraw
	err := db.Debug().Model(&TwoLevelWithdraw{}).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}
