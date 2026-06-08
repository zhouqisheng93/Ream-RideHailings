package service

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"taxi25k/common/models"
)

var (
	ErrOrderAmountZero = errors.New("订单金额必须大于0")
	ErrCouponValueZero = errors.New("现金券面值必须大于0")
	errDiscountRate    = fmt.Errorf("折扣率必须在%.2f-%.2f之间", MinDiscountRate, MaxDiscountRate)
)

const (
	CouponTypeDiscount = 1 // 折扣券
	CouponTypeCash     = 2 // 现金券
	CouponTypeFreeRide = 3 // 免费乘车券

	MaxDiscountRate = 99.99 // 最大折扣率
	MinDiscountRate = 0.01  // 最小折扣率
)

type DiscountCalculator interface {
	Calculate(orderAmount, couponValue float64) (discountAmount float64, finalAmount float64, err error)
	GetType() int
}

type DiscountCoupon struct{}

func (d *DiscountCoupon) Calculate(orderAmount, couponValue float64) (float64, float64, error) {
	if orderAmount <= 0 {
		return 0, orderAmount, ErrOrderAmountZero
	}
	if couponValue <= MinDiscountRate || couponValue > MaxDiscountRate {
		return 0, orderAmount, errDiscountRate
	}
	discount := orderAmount * (couponValue / 100)
	discount = math.Round(discount*100) / 100
	finalAmount := orderAmount - discount
	finalAmount = math.Max(finalAmount, 0)
	return discount, finalAmount, nil
}

func (d *DiscountCoupon) GetType() int {
	return CouponTypeDiscount
}

type CashCoupon struct{}

func (c *CashCoupon) Calculate(orderAmount, couponValue float64) (float64, float64, error) {
	if orderAmount <= 0 {
		return 0, orderAmount, ErrOrderAmountZero
	}
	if couponValue <= 0 {
		return 0, orderAmount, ErrCouponValueZero
	}
	if couponValue > orderAmount {
		return orderAmount, 0, nil
	}
	discount := math.Round(couponValue*100) / 100
	finalAmount := orderAmount - discount
	return discount, finalAmount, nil
}

func (c *CashCoupon) GetType() int {
	return CouponTypeCash
}

type FreeRideCoupon struct{}

func (f *FreeRideCoupon) Calculate(orderAmount, couponValue float64) (float64, float64, error) {
	if orderAmount <= 0 {
		return 0, orderAmount, ErrOrderAmountZero
	}
	discount := math.Round(orderAmount*100) / 100
	return discount, 0, nil
}

func (f *FreeRideCoupon) GetType() int {
	return CouponTypeFreeRide
}

func GetDiscountCalculator(couponType int) (DiscountCalculator, error) {
	switch couponType {
	case CouponTypeDiscount:
		return &DiscountCoupon{}, nil
	case CouponTypeCash:
		return &CashCoupon{}, nil
	case CouponTypeFreeRide:
		return &FreeRideCoupon{}, nil
	default:
		return nil, fmt.Errorf("未知的优惠券类型: %d", couponType)
	}
}

func ValidateCity(cities []string, startCity, endCity string) bool {
	if len(cities) == 0 {
		return true
	}
	startCityLower := strings.TrimSpace(strings.ToLower(startCity))
	endCityLower := strings.TrimSpace(strings.ToLower(endCity))
	for _, city := range cities {
		cityLower := strings.TrimSpace(strings.ToLower(city))
		if cityLower == startCityLower || cityLower == endCityLower {
			return true
		}
	}
	return false
}

func ValidateArea(areas []string, startArea, endArea string) bool {
	if len(areas) == 0 {
		return true
	}
	startAreaLower := strings.TrimSpace(strings.ToLower(startArea))
	endAreaLower := strings.TrimSpace(strings.ToLower(endArea))
	for _, area := range areas {
		areaLower := strings.TrimSpace(strings.ToLower(area))
		if areaLower == startAreaLower || areaLower == endAreaLower {
			return true
		}
	}
	return false
}

func ValidateCarType(carTypes []string, carType string) bool {
	if len(carTypes) == 0 {
		return true
	}
	carTypeLower := strings.TrimSpace(strings.ToLower(carType))
	for _, ct := range carTypes {
		ctLower := strings.TrimSpace(strings.ToLower(ct))
		if ctLower == carTypeLower {
			return true
		}
	}
	return false
}

func ValidateTimeRange(timeRanges []models.TimeRange) bool {
	if len(timeRanges) == 0 {
		return true
	}
	currentTime := time.Now().Format("15:04")

	for _, tr := range timeRanges {
		start := strings.TrimSpace(tr.Start)
		end := strings.TrimSpace(tr.End)
		if start == "" || end == "" {
			continue
		}
		if start <= end && currentTime >= start && currentTime <= end {
			return true
		}
		if start > end && (currentTime >= start || currentTime <= end) {
			return true
		}
	}
	return false
}
