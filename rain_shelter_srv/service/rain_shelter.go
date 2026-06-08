// Package service 避雨上车点导航微服务核心逻辑（JSON Codec gRPC 模式）
// 功能流程：接收查询请求 → 模拟生成推荐上车点 → 计算步行距离 → 返回带优惠券的列表
package service

import (
	"context"
	"log"
	"math"
	"time"

	"taxi25k/common/models"
	"taxi25k/common/pkg"
	"taxi25k/rain_shelter_srv/dao"
)

// Service 避雨上车点微服务（实现 pkg.RainShelterServer gRPC 接口）
type Service struct {
	pkg.UnimplementedRainShelterServer // 嵌入默认实现（向前兼容）
	dao                                *dao.RainShelterDAO
}

// NewService 创建避雨上车点服务实例
func NewService(d *dao.RainShelterDAO) *Service {
	return &Service{dao: d}
}

// ==================== 核心 RPC 方法 ====================

// GetPickupPoints 获取推荐避雨上车点列表
// 功能流程：
//  1. 参数校验
//  2. 基于城市名匹配预设上车点模板
//  3. 计算每个上车点到用户的步行距离/时间
//  4. 模拟空车数量
//  5. 为前2个最近点生成专属优惠券
//  6. 持久化推荐记录到 MySQL
//  7. 返回按推荐优先级排序的上车点列表
func (s *Service) GetPickupPoints(ctx context.Context, r *pkg.RainShelterPickupReq) (*pkg.RainShelterPickupResp, error) {
	// Step 1: 参数校验
	if r.UserId <= 0 {
		return &pkg.RainShelterPickupResp{Code: 400, Msg: "user_id 不能为空或小于等于0"}, nil
	}
	if r.Longitude < -180 || r.Longitude > 180 || r.Latitude < -90 || r.Latitude > 90 {
		return &pkg.RainShelterPickupResp{Code: 400, Msg: "经纬度坐标不合法"}, nil
	}
	if r.City == "" {
		return &pkg.RainShelterPickupResp{Code: 400, Msg: "城市名称不能为空"}, nil
	}

	nowMs := time.Now().UnixMilli()

	// Step 2: 获取城市预设上车点模板
	presets := getCityPickupPresets(r.City, r.Longitude, r.Latitude)

	// Step 3: 计算每个上车点的步行距离、评分、排序
	var pickupPoints []pkg.PickupPointItem
	var totalCars int32
	maxDistance := int32(0)
	for i := range presets {
		p := &presets[i]

		// 计算步行距离（Haversine 公式）
		p.WalkingDistanceM = haversineM(r.Longitude, r.Latitude, p.PointLng, p.PointLat)
		if p.WalkingDistanceM > maxDistance {
			maxDistance = p.WalkingDistanceM
		}

		// 步行时间（按 80米/分钟 估算）
		p.WalkingDurationMin = int32(math.Ceil(float64(p.WalkingDistanceM) / 80.0))

		// 模拟空车数量（距离越近空车数据越可信）
		p.AvailableCars = simulateCarCount(p.WalkingDistanceM, nowMs+int64(i))

		// 距离评分（距离越近分越高，0-100）
		p.DistanceScore = 0
		if maxDistance > 0 {
			p.DistanceScore = math.Round((1.0-float64(p.WalkingDistanceM)/float64(maxDistance))*100*10) / 10
		}
		if p.DistanceScore < 0 {
			p.DistanceScore = 0
		}

		totalCars += p.AvailableCars
	}

	// 按步行距离升序排列（最近的在最前）
	sortPresetsByDistance(presets)

	// Step 4: 为前2个最优点生成专属优惠券
	for i := 0; i < len(presets) && i < 2; i++ {
		presets[i].Coupon = generateRainCoupon(presets[i].PointName, nowMs+int64(i))
	}

	// Step 5: 转换为返回结构
	for _, p := range presets {
		pickupPoints = append(pickupPoints, p.toItem())
	}

	// Step 6: 持久化记录到 MySQL（仅在 DB 可用时）
	if s.dao != nil && len(presets) > 0 {
		var dbRecords []models.RainShelterPickupPoint
		for _, p := range presets {
			couponTitle := ""
			couponCode := ""
			if p.Coupon != nil {
				couponTitle = p.Coupon.Title
				couponCode = p.Coupon.CouponCode
			}
			dbRecords = append(dbRecords, models.RainShelterPickupPoint{
				UserId:             r.UserId,
				PointId:            p.PointId,
				PointName:          p.PointName,
				Longitude:          p.PointLng,
				Latitude:           p.PointLat,
				WalkingDistanceM:   p.WalkingDistanceM,
				WalkingDurationMin: p.WalkingDurationMin,
				AvailableCars:      p.AvailableCars,
				HasShelter:         p.HasShelter,
				ShelterType:        p.ShelterType,
				CouponTitle:        couponTitle,
				CouponCode:         couponCode,
				City:               r.City,
				PushStatus:         1, // 已推送
			})
		}
		if err := s.dao.BatchInsertPickupPoints(dbRecords); err != nil {
			log.Printf("[避雨上车点] 批量写入推荐记录失败: %v", err)
		}
		// 回填数据库ID
		for i := range dbRecords {
			pickupPoints[i].PointId = int32(dbRecords[i].ID)
		}
	}

	// Step 7: 组装天气提示语
	weatherTip := "当前可能有降雨，建议前往带雨棚的上车点打车，免被淋湿！"
	if totalCars >= 30 {
		weatherTip += " 附近空车较多，预计等待时间短。"
	} else if totalCars >= 15 {
		weatherTip += " 附近空车充足，快速接驾。"
	} else {
		weatherTip += " 雨天高峰时段，建议提前呼叫。"
	}

	log.Printf("[避雨上车点] userId=%d city=%s 推荐点数=%d 总空车=%d",
		r.UserId, r.City, len(pickupPoints), totalCars)

	return &pkg.RainShelterPickupResp{
		Code:         200,
		Msg:          "获取推荐避雨上车点成功",
		PickupPoints: pickupPoints,
		City:         r.City,
		TotalCars:    totalCars,
		WeatherTip:   weatherTip,
		ServerTime:   nowMs,
	}, nil
}

// ==================== 城市预设上车点模板 ====================

// pickupPreset 上车点预设模板
type pickupPreset struct {
	PointId           int32           // 上车点编号
	PointName         string          // 上车点名称
	PointLng          float64         // 上车点经度
	PointLat          float64         // 上车点纬度
	HasShelter        bool            // 是否有雨棚
	ShelterType       string          // 雨棚类型
	ShelterDesc       string          // 雨棚描述
	WalkingDistanceM  int32           // 步行距离（计算后填入）
	WalkingDurationMin int32          // 步行时间（计算后填入）
	AvailableCars     int32           // 空车数量（模拟后填入）
	DistanceScore     float64         // 距离评分（计算后填入）
	Coupon            *pkg.CouponInfo // 专属优惠券（计算后填入）
}

func (p pickupPreset) toItem() pkg.PickupPointItem {
	return pkg.PickupPointItem{
		PointId:            p.PointId,
		Name:               p.PointName,
		Longitude:          p.PointLng,
		Latitude:           p.PointLat,
		WalkingDistanceM:   p.WalkingDistanceM,
		WalkingDurationMin: p.WalkingDurationMin,
		AvailableCars:      p.AvailableCars,
		HasShelter:         p.HasShelter,
		ShelterType:        p.ShelterType,
		ShelterDescription: p.ShelterDesc,
		Coupon:             p.Coupon,
		DistanceScore:      p.DistanceScore,
	}
}

// cityPickupPresetDB 各核心城市预设避雨上车点
// 实际生产环境应接入地图POI + 实时天气API
var cityPickupPresetDB = map[string][]pickupPreset{
	"深圳市": {
		{PointId: 1, PointName: "科技园地铁站C口-雨棚上车点", PointLng: 113.9526, PointLat: 22.5431, HasShelter: true, ShelterType: "covered", ShelterDesc: "地铁站出口全遮盖雨棚，可容纳20人候车", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
		{PointId: 2, PointName: "高新园公交站-半遮盖上车点", PointLng: 113.9478, PointLat: 22.5405, HasShelter: true, ShelterType: "half", ShelterDesc: "公交站台遮阳棚可部分遮雨，建议撑伞步行30米", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
		{PointId: 3, PointName: "深圳湾创业广场-地下车库口", PointLng: 113.9445, PointLat: 22.5378, HasShelter: true, ShelterType: "covered", ShelterDesc: "地下车库入口全遮盖，有保安值守，可避雨候车", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
		{PointId: 4, PointName: "万象天地北门-商场雨棚区", PointLng: 113.9550, PointLat: 22.5450, HasShelter: true, ShelterType: "covered", ShelterDesc: "大型商场门口全覆盖雨棚，人流量大、接驾方便", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
		{PointId: 5, PointName: "海岸城购物中心-东门上客区", PointLng: 113.9388, PointLat: 22.5180, HasShelter: true, ShelterType: "covered", ShelterDesc: "购物中心东门全覆盖雨棚，有专门出租车候客区", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
	},
	"广州市": {
		{PointId: 101, PointName: "天河城北门-全覆盖上车点", PointLng: 113.3230, PointLat: 23.1291, HasShelter: true, ShelterType: "covered", ShelterDesc: "天河城北门全遮盖候车区，可容纳30人", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
		{PointId: 102, PointName: "珠江新城地铁B1口-雨棚区", PointLng: 113.3213, PointLat: 23.1190, HasShelter: true, ShelterType: "covered", ShelterDesc: "地铁站出口超大玻璃雨棚，雨天打车首选", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
		{PointId: 103, PointName: "正佳广场东南门-遮雨区", PointLng: 113.3275, PointLat: 23.1315, HasShelter: true, ShelterType: "half", ShelterDesc: "商场外遮阳棚可部分遮雨，建议优先选择全覆盖点", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
		{PointId: 104, PointName: "广州塔西广场-临时候车点", PointLng: 113.3233, PointLat: 23.1065, HasShelter: true, ShelterType: "covered", ShelterDesc: "广场中央全覆盖钢架雨棚，视野开阔、定位准确", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
	},
	"北京市": {
		{PointId: 201, PointName: "国贸地铁站C口-雨棚候车区", PointLng: 116.4612, PointLat: 39.9090, HasShelter: true, ShelterType: "covered", ShelterDesc: "地铁C口全覆盖雨棚，高峰期有交通协管引导", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
		{PointId: 202, PointName: "三里屯太古里南区-遮雨点", PointLng: 116.4545, PointLat: 39.9320, HasShelter: true, ShelterType: "half", ShelterDesc: "商圈入口半遮盖棚，建议撑伞步行至C口", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
		{PointId: 203, PointName: "中关村大街-科贸大厦门口", PointLng: 116.3150, PointLat: 39.9830, HasShelter: true, ShelterType: "covered", ShelterDesc: "科贸大厦全覆盖玻璃雨棚，紧邻公交站", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
	},
	"上海市": {
		{PointId: 301, PointName: "陆家嘴地铁站6号口-雨棚区", PointLng: 121.4997, PointLat: 31.2357, HasShelter: true, ShelterType: "covered", ShelterDesc: "地铁6号口全覆盖雨棚，直达东方明珠方向", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
		{PointId: 302, PointName: "南京东路步行街口-遮雨候车点", PointLng: 121.4840, PointLat: 31.2330, HasShelter: true, ShelterType: "half", ShelterDesc: "步行街入口半遮盖棚，打车排队人数较多", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
		{PointId: 303, PointName: "徐家汇美罗城-南门雨棚", PointLng: 121.4370, PointLat: 31.1950, HasShelter: true, ShelterType: "covered", ShelterDesc: "商场南门全覆盖雨棚，下雨天有工作人员引导", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
	},
	"杭州市": {
		{PointId: 401, PointName: "西湖银泰城门口-雨棚上车点", PointLng: 120.1650, PointLat: 30.2450, HasShelter: true, ShelterType: "covered", ShelterDesc: "银泰城正门全覆盖弧形雨棚，视野好", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
		{PointId: 402, PointName: "武林广场地铁站E口", PointLng: 120.1695, PointLat: 30.2760, HasShelter: true, ShelterType: "covered", ShelterDesc: "地铁E口全覆盖玻璃雨棚，可容纳15人候车", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
	},
	"成都市": {
		{PointId: 501, PointName: "IFS国际金融中心门口-遮雨区", PointLng: 104.0815, PointLat: 30.6540, HasShelter: true, ShelterType: "covered", ShelterDesc: "IFS正门全覆盖雨棚，有专属出租车通道", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
		{PointId: 502, PointName: "天府广场地铁站H口", PointLng: 104.0665, PointLat: 30.6580, HasShelter: true, ShelterType: "covered", ShelterDesc: "地铁H口超大全遮盖雨棚，直达天府广场", WalkingDistanceM: 0, WalkingDurationMin: 0, AvailableCars: 0, DistanceScore: 0, Coupon: nil},
	},
}

// getCityPickupPresets 根据城市名获取预设上车点
// 默认返回深圳市的数据
func getCityPickupPresets(city string, userLng, userLat float64) []pickupPreset {
	if presets, ok := cityPickupPresetDB[city]; ok {
		result := make([]pickupPreset, len(presets))
		copy(result, presets)
		return result
	}
	// fallback: 深圳
	result := make([]pickupPreset, len(cityPickupPresetDB["深圳市"]))
	copy(result, cityPickupPresetDB["深圳市"])
	return result
}

// ==================== 模拟引擎 ====================

// simulateCarCount 模拟附近空车数量
// 距离越近，可见空车的波动越大但均值更高
func simulateCarCount(distanceM int32, seed int64) int32 {
	base := int32(15 - distanceM/500) // 基础数量随距离递减
	if base < 1 {
		base = 1
	}
	if base > 20 {
		base = 20
	}
	// 随机波动 ±3
	delta := int32(seed % 7) - 3
	result := base + delta
	if result < 0 {
		result = 0
	}
	return result
}

// generateRainCoupon 生成雨天专属优惠券
func generateRainCoupon(pointName string, seed int64) *pkg.CouponInfo {
	// 优惠金额：5元或8元随机
	discount := int32(500 + (seed%2)*300) // 500分(5元) 或 800分(8元)

	return &pkg.CouponInfo{
		CouponId:       int32(9000 + seed%1000),
		Title:          "雨天出行立减" + yuanStr(discount) + "元券",
		DiscountAmount: discount,
		MinOrderAmount: 1000, // 最低消费10元
		ExpireMinutes:  30,   // 30分钟有效
		CouponCode:     generateCouponCode(seed),
	}
}

// yuanStr 分转元字符串
func yuanStr(fen int32) string {
	yuan := fen / 100
	jiao := (fen % 100) / 10
	if jiao == 0 {
		return string(rune('0'+yuan)) + ""
	}
	return string(rune('0'+yuan)) + "." + string(rune('0'+jiao))
}

// generateCouponCode 生成6位兑换码
func generateCouponCode(seed int64) string {
	chars := "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	code := make([]byte, 6)
	for i := 0; i < 6; i++ {
		idx := int((seed + int64(i*17)) % int64(len(chars)))
		code[i] = chars[idx]
	}
	return string(code)
}

// ==================== 排序 & 距离计算 ====================

// sortPresetsByDistance 按步行距离升序排列上车点
func sortPresetsByDistance(presets []pickupPreset) {
	for i := 0; i < len(presets)-1; i++ {
		for j := i + 1; j < len(presets); j++ {
			if presets[i].WalkingDistanceM > presets[j].WalkingDistanceM {
				presets[i], presets[j] = presets[j], presets[i]
			}
		}
	}
}

// haversineM 使用 Haversine 公式计算两点间距离（米）
func haversineM(lng1, lat1, lng2, lat2 float64) int32 {
	const earthR = 6371000.0 // 地球平均半径（米）

	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2.0 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return int32(earthR * c)
}
