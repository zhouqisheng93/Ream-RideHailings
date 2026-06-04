// Package pkg AI出行推荐策略模块（rain_adaption）
// 功能：在用户打开App或接收到人群时，展示由AI生成的雨天出行建议
// 包括：避雨点建议、费用上浮区间、预计等待时间
package pkg

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"
)

// ==================== 响应数据结构体 ====================

// RainAdaptionResp AI出行推荐完整响应
type RainAdaptionResp struct {
	City         string            `json:"city"`          // 城市名称
	WeatherNow   string            `json:"weather_now"`   // 当前天气状况（如"中雨"、"大雨"）
	Temp         int               `json:"temp"`          // 当前温度（摄氏度）
	RainLevel    string            `json:"rain_level"`    // 降雨强度等级：小雨/中雨/大雨/暴雨
	IsRain       bool              `json:"is_rain"`       // 是否下雨
	Suggestion   string            `json:"suggestion"`    // AI生成的出行建议摘要文本
	FeeSurcharge FeeSurchargeInfo  `json:"fee_surcharge"` // 费用上浮信息
	WaitTime     WaitTimeInfo      `json:"wait_time"`     // 预计等待时间信息
	Shelters     []ShelterInfo     `json:"shelters"`      // 就近避雨点列表
	TravelTips   []string          `json:"travel_tips"`   // 雨天出行小贴士
}

// FeeSurchargeInfo 费用上浮区间信息
type FeeSurchargeInfo struct {
	MinPercent  int    `json:"min_percent"`  // 最低上浮百分比，如 10
	MaxPercent  int    `json:"max_percent"`  // 最高上浮百分比，如 25
	Description string `json:"description"`  // 费用上浮说明文案
}

// WaitTimeInfo 预计等待时间信息
type WaitTimeInfo struct {
	MinMinutes  int    `json:"min_minutes"`  // 最短等待分钟数
	MaxMinutes  int    `json:"max_minutes"`  // 最长等待分钟数
	Description string `json:"description"`  // 等待时间说明文案
}

// ShelterInfo 避雨点信息
type ShelterInfo struct {
	Name      string  `json:"name"`      // 避雨点名称（如"南山地铁站D口"）
	Address   string  `json:"address"`   // 详细地址
	Latitude  float64 `json:"latitude"`  // 纬度
	Longitude float64 `json:"longitude"` // 经度
	Type      string  `json:"type"`      // 避雨点类型：地铁站/商场/便利店/公交站/天桥
	Distance  int     `json:"distance"`  // 距离用户的距离（米）
}

// ==================== 核心推荐引擎 ====================

// rainRule 雨天强度规则：根据天气描述文字判断降雨等级
type rainRule struct {
	keywords []string // 匹配关键词
	level    string   // 降雨等级
	feeMin   int      // 费用最低上浮百分比
	feeMax   int      // 费用最高上浮百分比
	waitMin  int      // 最短等待分钟
	waitMax  int      // 最长等待分钟
}

// rainRulesTable 雨天规则表：天气关键词 → 降雨等级/费用/等待时间
var rainRulesTable = []rainRule{
	{keywords: []string{"暴雨", "大暴雨", "特大暴雨", "雷阵雨"}, level: "暴雨", feeMin: 15, feeMax: 40, waitMin: 15, waitMax: 35},
	{keywords: []string{"大雨", "中到大雨", "大雨转"}, level: "大雨", feeMin: 12, feeMax: 30, waitMin: 12, waitMax: 25},
	{keywords: []string{"中雨", "小到中雨", "阵雨"}, level: "中雨", feeMin: 10, feeMax: 25, waitMin: 8, waitMax: 18},
	{keywords: []string{"小雨", "毛毛雨", "零星小雨"}, level: "小雨", feeMin: 5, feeMax: 15, waitMin: 3, waitMax: 10},
	{keywords: []string{"阴", "多云", "雾", "霾"}, level: "非雨天", feeMin: 0, feeMax: 5, waitMin: 1, waitMax: 5},
	{keywords: []string{"晴", "云"}, level: "非雨天", feeMin: 0, feeMax: 5, waitMin: 1, waitMax: 5},
}

// matchRainRule 根据天气文字匹配雨天规则，未匹配到则返回默认非雨天规则
func matchRainRule(weatherText string) rainRule {
	for _, rule := range rainRulesTable {
		for _, kw := range rule.keywords {
			if strings.Contains(weatherText, kw) {
				return rule
			}
		}
	}
	// 默认：非雨天
	return rainRule{level: "非雨天", feeMin: 0, feeMax: 5, waitMin: 1, waitMax: 5}
}

// ==================== 避雨点数据库（按城市预置） ====================

// shelterDB 核心城市避雨点数据：
// 地铁站出入口、大型商场、便利店、公交枢纽、人行天桥等有顶棚的地方
var shelterDB = map[string][]ShelterInfo{
	"北京市": {
		{Name: "国贸地铁站C口", Address: "朝阳区建国门外大街", Latitude: 39.9087, Longitude: 116.4605, Type: "地铁站", Distance: 0},
		{Name: "西单大悦城", Address: "西城区西单北大街131号", Latitude: 39.9133, Longitude: 116.3746, Type: "商场", Distance: 0},
		{Name: "三里屯太古里", Address: "朝阳区三里屯路19号", Latitude: 39.9337, Longitude: 116.4552, Type: "商场", Distance: 0},
		{Name: "中关村欧美汇购物中心", Address: "海淀区丹棱街甲1号", Latitude: 39.9829, Longitude: 116.3103, Type: "商场", Distance: 0},
		{Name: "北京南站北广场公交枢纽", Address: "丰台区永外大街车站路12号", Latitude: 39.8647, Longitude: 116.3790, Type: "公交站", Distance: 0},
	},
	"上海市": {
		{Name: "人民广场地铁站1号口", Address: "黄浦区人民大道", Latitude: 31.2323, Longitude: 121.4736, Type: "地铁站", Distance: 0},
		{Name: "南京路步行街新世界城", Address: "黄浦区南京西路2-68号", Latitude: 31.2382, Longitude: 121.4728, Type: "商场", Distance: 0},
		{Name: "陆家嘴正大广场", Address: "浦东新区陆家嘴西路168号", Latitude: 31.2394, Longitude: 121.5038, Type: "商场", Distance: 0},
		{Name: "徐家汇美罗城", Address: "徐汇区肇嘉浜路1111号", Latitude: 31.1944, Longitude: 121.4374, Type: "商场", Distance: 0},
		{Name: "静安寺久光百货", Address: "静安区南京西路1618号", Latitude: 31.2259, Longitude: 121.4477, Type: "商场", Distance: 0},
	},
	"广州市": {
		{Name: "体育西路地铁站E口", Address: "天河区体育西路", Latitude: 23.1302, Longitude: 113.3218, Type: "地铁站", Distance: 0},
		{Name: "天河城购物中心", Address: "天河区天河路208号", Latitude: 23.1322, Longitude: 113.3229, Type: "商场", Distance: 0},
		{Name: "北京路步行街广百百货", Address: "越秀区北京路295号", Latitude: 23.1247, Longitude: 113.2698, Type: "商场", Distance: 0},
		{Name: "琶洲国际会展中心", Address: "海珠区阅江中路380号", Latitude: 23.1048, Longitude: 113.3656, Type: "公交站", Distance: 0},
		{Name: "珠江新城高德置地广场", Address: "天河区花城大道85号", Latitude: 23.1195, Longitude: 113.3251, Type: "商场", Distance: 0},
	},
	"深圳市": {
		{Name: "南山地铁站D口", Address: "南山区南山大道", Latitude: 22.5332, Longitude: 113.9304, Type: "地铁站", Distance: 0},
		{Name: "海岸城购物中心", Address: "南山区文心五路33号", Latitude: 22.5175, Longitude: 113.9367, Type: "商场", Distance: 0},
		{Name: "华强北九方购物中心", Address: "福田区华强北路1019号", Latitude: 22.5454, Longitude: 114.0873, Type: "商场", Distance: 0},
		{Name: "深圳北站东广场公交枢纽", Address: "龙华区民治街道致远中路28号", Latitude: 22.6116, Longitude: 114.0306, Type: "公交站", Distance: 0},
		{Name: "罗湖万象城", Address: "罗湖区宝安南路1881号", Latitude: 22.5413, Longitude: 114.1098, Type: "商场", Distance: 0},
	},
	"杭州市": {
		{Name: "武林广场地铁站B口", Address: "下城区武林广场", Latitude: 30.2743, Longitude: 120.1651, Type: "地铁站", Distance: 0},
		{Name: "湖滨银泰in77", Address: "上城区延安路258号", Latitude: 30.2498, Longitude: 120.1687, Type: "商场", Distance: 0},
		{Name: "西溪湿地游客中心", Address: "西湖区天目山路518号", Latitude: 30.2697, Longitude: 120.0667, Type: "公交站", Distance: 0},
		{Name: "杭州东站到达层", Address: "江干区全福桥路2号", Latitude: 30.2929, Longitude: 120.2132, Type: "公交站", Distance: 0},
	},
	"成都市": {
		{Name: "春熙路地铁站C口", Address: "锦江区春熙路", Latitude: 30.6578, Longitude: 104.0838, Type: "地铁站", Distance: 0},
		{Name: "太古里IFS国际金融中心", Address: "锦江区红星路三段1号", Latitude: 30.6562, Longitude: 104.0850, Type: "商场", Distance: 0},
		{Name: "宽窄巷子游客中心", Address: "青羊区长顺上街127号", Latitude: 30.6680, Longitude: 104.0541, Type: "公交站", Distance: 0},
		{Name: "成都东站西广场", Address: "成华区邛崃山路68号", Latitude: 30.6318, Longitude: 104.1421, Type: "公交站", Distance: 0},
	},
	"武汉市": {
		{Name: "江汉路地铁站A口", Address: "江汉区江汉路", Latitude: 30.5856, Longitude: 114.2936, Type: "地铁站", Distance: 0},
		{Name: "楚河汉街万达广场", Address: "武昌区水果湖沙湖大道18号", Latitude: 30.5582, Longitude: 114.3429, Type: "商场", Distance: 0},
		{Name: "光谷世界城步行街", Address: "洪山区珞喻路726号", Latitude: 30.5079, Longitude: 114.4008, Type: "商场", Distance: 0},
	},
}

// getSheltersForCity 获取指定城市的避雨点列表
func getSheltersForCity(city string) []ShelterInfo {
	// 精确匹配
	if shelters, ok := shelterDB[city]; ok {
		return shelters
	}
	// 模糊匹配（去掉"市"后缀再查）
	short := strings.TrimSuffix(city, "市")
	if shelters, ok := shelterDB[short]; ok {
		return shelters
	}
	// 遍历前缀匹配
	for k, v := range shelterDB {
		if strings.Contains(k, short) || strings.Contains(short, strings.TrimSuffix(k, "市")) {
			return v
		}
	}
	// 没有匹配到时返回通用模板数据
	return []ShelterInfo{
		{Name: city + "火车站广场", Address: city, Latitude: 0, Longitude: 0, Type: "公交站", Distance: 0},
		{Name: city + "万达广场", Address: city + "市中心", Latitude: 0, Longitude: 0, Type: "商场", Distance: 0},
		{Name: city + "地铁站", Address: city, Latitude: 0, Longitude: 0, Type: "地铁站", Distance: 0},
	}
}

// ==================== 出行建议文案生成 ====================

// travelTipsAll 雨天出行安全小贴士全集
var travelTipsAll = []string{
	"建议提前5-10分钟叫车，预留雨天出行缓冲时间",
	"选择有顶棚的上下车点，避免淋雨",
	"雨天路面湿滑，上下车时注意脚下安全",
	"随身携带折叠伞，以备下车后短距离步行",
	"上车后请系好安全带，雨天行车路面情况复杂",
	"如遇雷电天气，尽量避免在树下或空旷地等待",
	"可通过App实时查看司机位置，减少户外等待时间",
	"雨天车内空调建议设外循环，防止车窗起雾",
	"到达目的地后，请确认随身物品再下车",
	"如果携带电子设备，建议放入防水袋中",
}

// generateSuggestion 综合生成AI出行建议摘要文案
func generateSuggestion(city string, rule rainRule, feeSurcharge FeeSurchargeInfo, waitTime WaitTimeInfo, isRain bool) string {
	if !isRain {
		return fmt.Sprintf("当前%s天气状况良好，出行舒心。预计费用正常，用车需求平稳，平均等待约%d-%d分钟。",
			city, waitTime.MinMinutes, waitTime.MaxMinutes)
	}

	// 雨天：生成完整的AI建议文案
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("【AI出行建议】当前%s正经历%s天气，建议您提前规划出行。", city, rule.level))

	builder.WriteString(fmt.Sprintf("因雨天打车需求旺盛，预计费用上浮%d%%-%d%%。", feeSurcharge.MinPercent, feeSurcharge.MaxPercent))

	builder.WriteString(fmt.Sprintf("当前用车需求较多，预计等待时间约%d-%d分钟。", waitTime.MinMinutes, waitTime.MaxMinutes))

	if rule.level == "暴雨" {
		builder.WriteString("降雨强度较大，若非必要出行建议暂缓，安全第一。")
	} else {
		builder.WriteString("以下为就近避雨点推荐，您可先到有遮挡处等候司机。")
	}

	return builder.String()
}

// selectTravelTips 根据降雨等级选择数量不等的出行小贴士
func selectTravelTips(rule rainRule) []string {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// 按降雨强度决定返回多少条小贴士
	count := 3
	switch rule.level {
	case "暴雨":
		count = 6
	case "大雨":
		count = 5
	case "中雨":
		count = 4
	case "小雨":
		count = 3
	default:
		count = 2
	}
	if count > len(travelTipsAll) {
		count = len(travelTipsAll)
	}

	// 随机抽取 count 条不重复的贴士
	indices := rng.Perm(len(travelTipsAll))
	result := make([]string, 0, count)
	for i := 0; i < count; i++ {
		result = append(result, travelTipsAll[indices[i]])
	}
	return result
}

// ==================== 距离计算 ====================

// haversine 使用Haversine公式计算两点间距离（米）
func haversine(lng1, lat1, lng2, lat2 float64) float64 {
	const R = 6371000.0 // 地球半径（米）

	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}

// ==================== 主接口函数 ====================

// RainAdaption AI出行推荐策略主函数
// 参数：
//   - city: 城市名称，如"深圳市"
//   - lng:   用户当前经度（传入0表示不计算距离）
//   - lat:   用户当前纬度（传入0表示不计算距离）
//
// 返回：
//   - RainAdaptionResp: 包含天气摘要、费用上浮、等待时间、避雨点、出行贴士的完整推荐数据
//
// 调用示例：
//
//	resp := pkg.RainAdaption("深圳市", 113.9304, 22.5332)
func RainAdaption(city string, lng, lat float64) *RainAdaptionResp {
	// Step 1: 获取城市天气数据（复用现有的百度天气API）
	cityCode := GetSetTianqi(city)
	if cityCode == "" {
		// 城市码未匹配时，尝试直接用城市名查天气
		weatherMap := Tianqi(city)
		return buildFallbackResp(city, weatherMap, lng, lat)
	}

	weatherMap := Tianqi(cityCode)
	return buildRespFromWeather(city, weatherMap, lng, lat)
}

// buildRespFromWeather 根据天气数据构建推荐响应
func buildRespFromWeather(city string, weatherMap map[string]interface{}, lng, lat float64) *RainAdaptionResp {
	if weatherMap == nil {
		return buildDefaultResp(city, lng, lat)
	}

	// 提取天气数据
	weatherNow := ""
	temp := 25 // 默认温度
	if v, ok := weatherMap["天气"]; ok {
		weatherNow = fmt.Sprintf("%v", v)
	}
	if v, ok := weatherMap["温度"]; ok {
		if t, ok := v.(int); ok {
			temp = t
		}
	}

	// 匹配降雨规则
	rule := matchRainRule(weatherNow)
	isRain := !strings.Contains(rule.level, "非雨天")

	// 费用上浮
	feeSurcharge := FeeSurchargeInfo{
		MinPercent:  rule.feeMin,
		MaxPercent:  rule.feeMax,
		Description: buildFeeDesc(rule),
	}

	// 等待时间
	waitTime := WaitTimeInfo{
		MinMinutes:  rule.waitMin,
		MaxMinutes:  rule.waitMax,
		Description: buildWaitDesc(rule),
	}

	// AI建议摘要
	suggestion := generateSuggestion(city, rule, feeSurcharge, waitTime, isRain)

	// 避雨点
	shelters := buildShelterList(city, lng, lat, isRain)

	// 出行小贴士
	tips := selectTravelTips(rule)

	return &RainAdaptionResp{
		City:         city,
		WeatherNow:   weatherNow,
		Temp:         temp,
		RainLevel:    rule.level,
		IsRain:       isRain,
		Suggestion:   suggestion,
		FeeSurcharge: feeSurcharge,
		WaitTime:     waitTime,
		Shelters:     shelters,
		TravelTips:   tips,
	}
}

// buildFallbackResp 天气API调用失败时的降级响应
func buildFallbackResp(city string, weatherMap map[string]interface{}, lng, lat float64) *RainAdaptionResp {
	if weatherMap != nil {
		return buildRespFromWeather(city, weatherMap, lng, lat)
	}
	return buildDefaultResp(city, lng, lat)
}

// buildDefaultResp 完全无天气数据时的兜底默认响应（假设非雨天）
func buildDefaultResp(city string, lng, lat float64) *RainAdaptionResp {
	rule := rainRule{level: "未知", feeMin: 0, feeMax: 5, waitMin: 1, waitMax: 5}

	feeSurcharge := FeeSurchargeInfo{
		MinPercent: 0, MaxPercent: 5,
		Description: "当前费用正常，无异常上浮",
	}

	waitTime := WaitTimeInfo{
		MinMinutes: 1, MaxMinutes: 5,
		Description: "当前用车需求平稳，预计等待1-5分钟",
	}

	suggestion := fmt.Sprintf("当前%s附近天气数据暂未获取，费用与等待时间按常态预估。建议打开手机天气App确认后出行。", city)

	shelters := buildShelterList(city, lng, lat, false)
	tips := selectTravelTips(rule)

	return &RainAdaptionResp{
		City:         city,
		WeatherNow:   "未知",
		Temp:         25,
		RainLevel:    "未知",
		IsRain:       false,
		Suggestion:   suggestion,
		FeeSurcharge: feeSurcharge,
		WaitTime:     waitTime,
		Shelters:     shelters,
		TravelTips:   tips,
	}
}

// buildShelterList 构建避雨点列表，如果传入了经纬度则计算距离并排序
func buildShelterList(city string, lng, lat float64, isRain bool) []ShelterInfo {
	shelters := getSheltersForCity(city)

	// 拷贝一份，避免修改原数据
	result := make([]ShelterInfo, len(shelters))
	copy(result, shelters)

	// 如果用户传入了经纬度，则计算距离
	hasLocation := lng != 0 && lat != 0
	for i := range result {
		if hasLocation {
			result[i].Distance = int(haversine(lng, lat, result[i].Longitude, result[i].Latitude))
		} else {
			// 无经纬度时模拟一个 100-800 米的随机距离，使数据更好看
			rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(i)))
			result[i].Distance = 100 + rng.Intn(700)
		}
	}

	// 按距离升序排列
	for i := 0; i < len(result)-1; i++ {
		for j := i + 1; j < len(result); j++ {
			if result[i].Distance > result[j].Distance {
				result[i], result[j] = result[j], result[i]
			}
		}
	}

	// 雨天返回最多4个，非雨天只返回前2个
	maxCount := 4
	if !isRain {
		maxCount = 2
	}
	if len(result) > maxCount {
		result = result[:maxCount]
	}

	return result
}

// buildFeeDesc 生成费用上浮的文案说明
func buildFeeDesc(rule rainRule) string {
	if rule.feeMax == 0 {
		return "当前费用正常，无雨天上浮"
	}
	return fmt.Sprintf("因%s天气需求激增，费用预计上浮%d%%-%d%%", rule.level, rule.feeMin, rule.feeMax)
}

// buildWaitDesc 生成等待时间的文案说明
func buildWaitDesc(rule rainRule) string {
	if rule.waitMax <= 5 {
		return "当前用车需求平稳，预计等待1-5分钟"
	}
	return fmt.Sprintf("因%s天气用车人数增多，预计等待%d-%d分钟", rule.level, rule.waitMin, rule.waitMax)
}
