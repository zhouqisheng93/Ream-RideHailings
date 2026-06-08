package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"

	"gorm.io/gorm"
)

var errInvalidTimeLocationRuleType = errors.New("时间位置规则的类型无效")

type TimeLocation struct {
	gorm.Model
	Name             string           `gorm:"type:varchar(64);not null;index:idx_coupon_search,priority:3;comment:优惠券名称 (如:上海周中打车券)" json:"name"`
	Type             int              `gorm:"type:tinyint(1);not null;index:idx_coupon_search,priority:2;comment:类型: 1=折扣券, 2=现金券, 3=免费乘车" json:"type"`
	Value            float64          `gorm:"type:decimal(10,2);not null;comment:面值/折扣率 (现金存金额, 折扣存0-100的数值)" json:"value"`
	MinAmount        float64          `gorm:"type:decimal(10,2);default:0.00;not null;index;comment:最低消费门槛 (满X元可用)" json:"min_amount"`
	TimeLocationRule TimeLocationRule `gorm:"type:json;not null;comment:适用时间地点规则（JSON格式）" json:"time_location_rule"`
	IssueCount       int              `gorm:"type:int;not null;default:0;comment:发行总数量限制" json:"issue_count"`
	IssuedCount      int              `gorm:"type:int;not null;default:0;comment:已发行数量 (用于防止超发，需配合Redis计数器)" json:"issued_count"`
	Status           int              `gorm:"type:tinyint(1);not null;index:idx_coupon_search,priority:1;comment:状态: 1=草稿, 2=已发布, 3=已下架, 4=已结束" json:"status"`
}

// TimeRange 规定那些时间段可以使用
type TimeRange struct {
	Start string `json:"start"` // "07:00"
	End   string `json:"end"`   // "09:00"
}

// TimeLocationRule 时间地点规则
type TimeLocationRule struct {
	Cities     []string    `json:"cities"`      // 适用城市列表
	Areas      []string    `json:"areas"`       // 适用行政区列表（可选）
	TimeRanges []TimeRange `json:"time_ranges"` // 适用时间段列表
	CarTypes   []string    `json:"car_types"`   // 适用车型列表
}

func (t *TimeLocation) TableName() string {
	return "time_locations"
}

func (t *TimeLocation) FirstTimeLocation(db *gorm.DB, id int) error {
	return db.Where("id=?", id).First(t).Error
}

// Value 这里不要给我加*号
func (t TimeLocationRule) Value() (driver.Value, error) {
	return json.Marshal(t)
}

func (t *TimeLocationRule) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errInvalidTimeLocationRuleType
	}
	return json.Unmarshal(bytes, t)
}
