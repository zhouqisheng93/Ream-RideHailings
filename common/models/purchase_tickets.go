package models

import (
	"gorm.io/gorm"
	"time"
)

// 票类型常量
const (
	TicketTypeOneWay = 1 // 单程
	TicketTypeRound  = 2 // 往返
)

// 票状态常量
const (
	TicketStatusUnused  = 1 // 未使用
	TicketStatusUsed    = 2 // 已使用
	TicketStatusExpired = 3 // 已过期
	TicketStatusRefund  = 4 // 已退票
)

// 业务类型常量（货车/顺风车）
const (
	BizTypeTruck   = 1 // 货车
	BizTypeCarpool = 2 // 顺风车
)

// PurchaseTickets 购票预订表
// 用户预订车票（支持货车/顺风车两种业务类型），记录票务全生命周期
type PurchaseTickets struct {
	gorm.Model
	UserID           int       `gorm:"type:int;index;comment:用户ID"`
	OrderNo          string    `gorm:"type:varchar(100);uniqueIndex;comment:订单编号"`
	TicketNo         string    `gorm:"type:varchar(100);uniqueIndex;comment:票号"`
	BizType          int       `gorm:"type:tinyint;comment:业务类型 1-货车 2-顺风车"`
	TicketType       int       `gorm:"type:tinyint;default:1;comment:票类型 1-单程 2-往返"`
	TicketStatus     int       `gorm:"type:tinyint;default:1;comment:票状态 1-未使用 2-已使用 3-已过期 4-已退票"`
	TicketPrice      float64   `gorm:"type:decimal(10,2);comment:票价"`
	StartAddress     string    `gorm:"type:varchar(255);comment:出发地"`
	StartLng         float64   `gorm:"type:decimal(10,6);comment:出发经度"`
	StartLat         float64   `gorm:"type:decimal(10,6);comment:出发纬度"`
	EndAddress       string    `gorm:"type:varchar(255);comment:目的地"`
	EndLng           float64   `gorm:"type:decimal(10,6);comment:目的经度"`
	EndLat           float64   `gorm:"type:decimal(10,6);comment:目的纬度"`
	Distance         int       `gorm:"type:int;comment:预估里程（米）"`
	Duration         int       `gorm:"type:int;comment:预估时长（秒）"`
	DepartureTime    int64     `gorm:"type:bigint;comment:发车时间(Unix时间戳)"`
	EstArrivalTime   int64     `gorm:"type:bigint;comment:预计到达时间(Unix时间戳)"`
	TicketExpireTime time.Time `gorm:"type:datetime;comment:票过期时间"`
	PassengerInfo    string    `gorm:"type:varchar(1000);comment:乘客信息JSON（姓名、手机号等）"`
	PayStatus        int       `gorm:"type:tinyint;default:1;comment:支付状态 1-待支付 2-已支付 3-取消支付"`
	PayType          int       `gorm:"type:tinyint;default:0;comment:支付方式 1-微信 2-支付宝 3-余额"`
	PayAmount        float64   `gorm:"type:decimal(10,2);comment:实际支付金额"`
	TradeNo          string    `gorm:"type:varchar(64);comment:第三方交易号"`
}
