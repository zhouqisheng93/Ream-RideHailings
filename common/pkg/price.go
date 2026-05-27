package pkg

import (
	"math"
)

// FareConfig 计价配置（可放到配置文件）
type FareConfig struct {
	BasePrice float64 // 起步价
	BaseKM    float64 // 起步里程
	PerKM     float64 // 每公里单价
	MinPrice  float64 // 最低消费
}

// CalcFare 核心计价：距离(km) → 总价
func CalcFare(distanceKM float64, cfg FareConfig) float64 {
	total := cfg.BasePrice

	// 超起步里程加价
	if distanceKM > cfg.BaseKM {
		extra := distanceKM - cfg.BaseKM
		total += extra * cfg.PerKM
	}

	// 不低于最低消费
	if total < cfg.MinPrice {
		total = cfg.MinPrice
	}

	// 保留2位小数
	return math.Round(total*100) / 100
}
