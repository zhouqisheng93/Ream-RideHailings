// Package models 道路积水上报数据模型（flood_report）
// 用于存储用户反馈的积水路况信息及风险评估结果
package models

import "gorm.io/gorm"

// FloodReport 积水上报记录表
// 用户通过App拍摄照片并上报积水点坐标，系统自动进行风险评估
type FloodReport struct {
	gorm.Model
	UserId          int64   `gorm:"type:bigint;index:idx_flood_user;not null;comment:上报用户ID" json:"user_id"`
	FileURL         string  `gorm:"type:varchar(500);not null;comment:积水照片七牛云URL" json:"file_url"`
	FileName        string  `gorm:"type:varchar(255);comment:原始文件名" json:"file_name"`
	FileSize        int64   `gorm:"type:bigint;default:0;comment:文件大小(字节)" json:"file_size"`
	Longitude       float64 `gorm:"type:decimal(10,6);not null;comment:积水点经度(GCJ-02)" json:"longitude"`
	Latitude        float64 `gorm:"type:decimal(10,6);not null;comment:积水点纬度(GCJ-02)" json:"latitude"`
	City            string  `gorm:"type:varchar(50);index:idx_flood_city;not null;comment:所属城市" json:"city"`
	Description     string  `gorm:"type:varchar(500);comment:用户备注描述" json:"description"`
	RiskLevel       string  `gorm:"type:varchar(20);index:idx_flood_risk;not null;comment:风险等级(low/medium/high/critical)" json:"risk_level"`
	RiskDescription string  `gorm:"type:varchar(1000);comment:风险评估详细说明" json:"risk_description"`
	AlertTriggered  bool    `gorm:"type:tinyint(1);default:0;comment:是否触发区域预警" json:"alert_triggered"`
	AlertMessage    string  `gorm:"type:varchar(500);comment:预警消息" json:"alert_message"`
	Status          int     `gorm:"type:tinyint;default:1;comment:处理状态 1-待处置 2-处置中 3-已解决" json:"status"`
}

// TableName 自定义表名
func (FloodReport) TableName() string {
	return "flood_reports"
}

// ==================== 积水风险等级常量 ====================

const (
	FloodRiskLow      = "low"      // 低风险：该区域暂无积水风险
	FloodRiskMedium   = "medium"   // 中风险：该区域偶有积水，请注意观察
	FloodRiskHigh     = "high"     // 高风险：该区域易积水，建议绕行
	FloodRiskCritical = "critical" // 严重积水：该区域积水严重，请勿靠近
)

// FloodRiskLabels 风险等级对应的中文标签
var FloodRiskLabels = map[string]string{
	FloodRiskLow:      "低风险",
	FloodRiskMedium:   "中风险",
	FloodRiskHigh:     "高风险",
	FloodRiskCritical: "严重积水",
}
