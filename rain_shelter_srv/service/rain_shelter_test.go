package service

import (
	"fmt"
	"testing"

	"taxi25k/common/pkg"
)

// TestRainShelterPickup 集成测试：验证避雨上车点推荐全流程
func TestRainShelterPickup(t *testing.T) {
	s := &Service{} // dao 为 nil，走纯模拟路径

	// 模拟用户在深圳科技园附近（下雨天）
	req := &pkg.RainShelterPickupReq{
		UserId:    1001,
		Longitude: 113.95, // 深圳科技园
		Latitude:  22.54,
		City:      "深圳市",
	}

	resp, err := s.GetPickupPoints(nil, req)
	if err != nil {
		t.Fatalf("调用失败: %v", err)
	}

	if resp.Code != 200 {
		t.Fatalf("期望 Code=200，实际 Code=%d, Msg=%s", resp.Code, resp.Msg)
	}

	fmt.Println("========== 避雨上车点推荐结果 ==========")
	fmt.Printf("城市: %s\n", resp.City)
	fmt.Printf("总空车数: %d\n", resp.TotalCars)
	fmt.Printf("天气提示: %s\n", resp.WeatherTip)
	fmt.Printf("服务时间: %d\n\n", resp.ServerTime)

	if len(resp.PickupPoints) == 0 {
		t.Fatal("推荐上车点列表为空")
	}

	for i, pt := range resp.PickupPoints {
		fmt.Printf("--- 推荐 #%d ---\n", i+1)
		fmt.Printf("  名称: %s\n", pt.Name)
		fmt.Printf("  坐标: (%.4f, %.4f)\n", pt.Longitude, pt.Latitude)
		fmt.Printf("  步行距离: %d米 (约%d分钟)\n", pt.WalkingDistanceM, pt.WalkingDurationMin)
		fmt.Printf("  空车数: %d辆\n", pt.AvailableCars)
		fmt.Printf("  雨棚: %v (%s)\n", pt.HasShelter, pt.ShelterType)
		fmt.Printf("  描述: %s\n", pt.ShelterDescription)
		fmt.Printf("  距离评分: %.1f\n", pt.DistanceScore)
		if pt.Coupon != nil {
			fmt.Printf("  优惠券: %s (立减%d分, 最低%d分, %d分钟有效, 兑换码:%s)\n",
				pt.Coupon.Title, pt.Coupon.DiscountAmount,
				pt.Coupon.MinOrderAmount, pt.Coupon.ExpireMinutes, pt.Coupon.CouponCode)
		} else {
			fmt.Printf("  优惠券: 无\n")
		}
		fmt.Println()
	}

	// 验证：至少有一个全额遮盖的上车点
	foundCovered := false
	for _, pt := range resp.PickupPoints {
		if pt.HasShelter && pt.ShelterType == "covered" {
			foundCovered = true
			break
		}
	}
	if !foundCovered {
		t.Error("未找到全覆盖雨棚上车点")
	}

	// 验证：距最近点的步行距离应在合理范围（<5km）
	if resp.PickupPoints[0].WalkingDistanceM > 5000 {
		t.Errorf("最近上车点步行距离异常: %d米", resp.PickupPoints[0].WalkingDistanceM)
	}

	// 验证：至少有一个优惠券
	hasCoupon := false
	for _, pt := range resp.PickupPoints {
		if pt.Coupon != nil {
			hasCoupon = true
			break
		}
	}
	if !hasCoupon {
		t.Error("未生成专属优惠券")
	}

	t.Logf("测试通过！共推荐 %d 个上车点，总空车 %d 辆", len(resp.PickupPoints), resp.TotalCars)
}

// TestRainShelterPickupMultiCity 测试多城市支持
func TestRainShelterPickupMultiCity(t *testing.T) {
	s := &Service{}

	cities := []struct {
		name string
		lng  float64
		lat  float64
	}{
		{"深圳市", 113.95, 22.54},
		{"广州市", 113.32, 23.12},
		{"北京市", 116.45, 39.92},
		{"上海市", 121.49, 31.23},
	}

	for _, c := range cities {
		req := &pkg.RainShelterPickupReq{
			UserId:    1001,
			Longitude: c.lng,
			Latitude:  c.lat,
			City:      c.name,
		}
		resp, err := s.GetPickupPoints(nil, req)
		if err != nil {
			t.Errorf("城市[%s]调用失败: %v", c.name, err)
			continue
		}
		if resp.Code != 200 {
			t.Errorf("城市[%s]返回错误: %s", c.name, resp.Msg)
			continue
		}
		fmt.Printf("[%s] 推荐 %d 个上车点, 总空车 %d 辆, 提示: %s\n",
			c.name, len(resp.PickupPoints), resp.TotalCars, resp.WeatherTip)
	}

	t.Log("多城市测试完成")
}
