package pkg

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// 高德地图 API 地址
	GeoCodeURL         = "https://restapi.amap.com/v3/geocode/geo"       // 地理编码
	ReGeoCodeURL       = "https://restapi.amap.com/v3/geocode/regeo"     // 逆地理编码
	PlaceSearchURL     = "https://restapi.amap.com/v3/place/around"      // 周边搜索
	PlaceTextURL       = "https://restapi.amap.com/v3/place/text"        // 关键字搜索
	DrivingRouteURL    = "https://restapi.amap.com/v3/direction/driving" // 驾车路线规划
	DistanceMeasureURL = "https://restapi.amap.com/v3/distance"          // 距离测量
)

// ========== 高德 API 响应结构体 ==========

// 驾车路线规划响应
type DrivingRouteResponse struct {
	Status string `json:"status"`
	Info   string `json:"info"`
	Route  struct {
		Origin      string        `json:"origin"`
		Destination string        `json:"destination"`
		TaxiCost    string        `json:"taxi_cost"`
		Paths       []DrivingPath `json:"paths"`
	} `json:"route"`
}

// 驾车路线方案
type DrivingPath struct {
	Distance      string        `json:"distance"`       // 距离(米)
	Duration      string        `json:"duration"`       // 时长(秒)
	Strategy      string        `json:"strategy"`       // 策略说明
	Tolls         string        `json:"tolls"`          // 过路费(分)
	TollDistance  string        `json:"toll_distance"`  // 收费路段长度(米)
	TrafficLights string        `json:"traffic_lights"` // 红绿灯数
	Restriction   string        `json:"restriction"`    // 限行
	Steps         []DrivingStep `json:"steps"`
}

// FlexStringArray 兼容 JSON 字符串或字符串数组
type FlexStringArray []string

func (f *FlexStringArray) UnmarshalJSON(data []byte) error {
	// 先尝试解析为字符串
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*f = []string{s}
		return nil
	}
	// 再尝试解析为字符串数组
	var arr []string
	if err := json.Unmarshal(data, &arr); err == nil {
		*f = arr
		return nil
	}
	// 都不是，设为空
	*f = []string{}
	return nil
}

// 驾车路线分段
type DrivingStep struct {
	Instruction     string          `json:"instruction"`      // 导航指示
	Road            string          `json:"road"`             // 道路名称
	RoadNumber      string          `json:"road_number"`      // 道路编号
	Distance        string          `json:"distance"`         // 此段距离(米)
	Duration        string          `json:"duration"`         // 此段耗时(秒)
	Polyline        string          `json:"polyline"`         // 坐标点串
	Action          FlexStringArray `json:"action"`           // 到达动作
	AssistantAction FlexStringArray `json:"assistant_action"` // 辅助动作
	Orientation     string          `json:"orientation"`      // 方向
	Tolls           string          `json:"tolls"`            // 过路费
	TollRoad        FlexStringArray `json:"toll_road"`        // 收费路段名称
}

// 距离测量响应
type DistanceResponse struct {
	Status  string           `json:"status"`
	Info    string           `json:"info"`
	Results []DistanceResult `json:"results"`
}

type DistanceResult struct {
	OriginID string `json:"origin_id"`
	DestID   string `json:"dest_id"`
	Distance string `json:"distance"` // 距离(米)
	Duration string `json:"duration"` // 驾车耗时(秒)
}

// 周边搜索响应
type AroundSearchResponse struct {
	Status string      `json:"status"`
	Info   string      `json:"info"`
	Count  string      `json:"count"`
	POIs   []AroundPOI `json:"pois"`
}

type AroundPOI struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	Location string `json:"location"`
	Distance string `json:"distance"`
	TypeDesc string `json:"type"` // POI类型
}

// ========== 封装的高德客户端 ==========

type AmapClient struct {
	key        string
	httpClient *http.Client
}

func NewAmapClient(apiKey string) *AmapClient {
	return &AmapClient{
		key: apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// ---------- 地理编码 ----------

type GeoCodeResult struct {
	Location string // "lng,lat"
}

// GeoCode 地理编码：地址 → 经纬度
func (c *AmapClient) GeoCode(address, city string) (float64, float64, error) {
	params := url.Values{}
	params.Add("key", c.key)
	params.Add("address", address)
	if city != "" {
		params.Add("city", city)
	}
	params.Add("output", "json")

	reqURL := fmt.Sprintf("https://restapi.amap.com/v3/geocode/geo?%s", params.Encode())

	resp, err := c.httpClient.Get(reqURL)
	if err != nil {
		return 0, 0, fmt.Errorf("请求高德地图失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, 0, fmt.Errorf("读取响应失败: %w", err)
	}

	var result struct {
		Status   string          `json:"status"`
		Info     string          `json:"info"`
		Geocodes []GeoCodeResult `json:"geocodes"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return 0, 0, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Status != "1" || len(result.Geocodes) == 0 {
		return 0, 0, fmt.Errorf("高德地图 API 错误: %s", result.Info)
	}

	var lng, lat float64
	_, err = fmt.Sscanf(result.Geocodes[0].Location, "%f,%f", &lng, &lat)
	if err != nil {
		return 0, 0, fmt.Errorf("解析经纬度失败: %w", err)
	}

	return lng, lat, nil
}

// ---------- 驾车路线规划（基础版，向后兼容） ----------

// RoutePlan 基础路线规划，返回距离(米)、时间(秒)
func (c *AmapClient) RoutePlan(ctx context.Context, origin, destination string) (int, int, error) {
	resp, err := c.RoutePlanV2(ctx, origin, destination, "", 0, "base")
	if err != nil {
		return 0, 0, err
	}
	return resp.DistanceMeters, resp.DurationSeconds, nil
}

// ---------- 驾车路线规划（完整版，打车场景使用） ----------

type RoutePlanDetail struct {
	Origin          string            // 起点
	Destination     string            // 终点
	TaxiCost        string            // 打车预估费用
	DistanceMeters  int               // 推荐路线距离(米)
	DurationSeconds int               // 推荐路线时长(秒)
	Paths           []RoutePathDetail // 所有路线方案
}

type RoutePathDetail struct {
	Distance      int
	Duration      int
	Strategy      string
	Tolls         int64  // 过路费(分)
	TollDistance  int    // 收费路段长度(米)
	TrafficLights int    // 红绿灯数
	Restriction   int    // 限行
	Polyline      string // 整条路线坐标点串
	Steps         []RouteStepDetail
}

type RouteStepDetail struct {
	Instruction     string
	RoadName        string
	RoadNumber      string
	Distance        int
	Duration        int
	Polyline        string
	Action          string
	AssistantAction string
	Orientation     string
	Tolls           string
	TollRoad        string
}

// RoutePlanV2 完整路线规划（打车场景核心）
//   - origin/destination: "lng,lat"
//   - waypoints: "lng1,lat1;lng2,lat2" (空字符串表示无)
//   - strategy: 0-速度优先 1-费用优先 2-距离优先 3-避开拥堵 4-多策略
//   - extensions: "base"仅基本 "all"含导航步骤/路况
func (c *AmapClient) RoutePlanV2(ctx context.Context, origin, destination, waypoints string, strategy int, extensions string) (*RoutePlanDetail, error) {
	params := url.Values{}
	params.Add("key", c.key)
	params.Add("origin", origin)
	params.Add("destination", destination)
	params.Add("strategy", strconv.Itoa(strategy))
	params.Add("output", "json")
	params.Add("extensions", extensions)
	if waypoints != "" {
		params.Add("waypoints", waypoints)
	}

	reqURL := fmt.Sprintf("%s?%s", DrivingRouteURL, params.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求高德失败: %w", err)
	}
	defer resp.Body.Close()

	var raw DrivingRouteResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if raw.Status != "1" || len(raw.Route.Paths) == 0 {
		return nil, fmt.Errorf("高德路线规划API错误: %s", raw.Info)
	}

	// 组装结果为结构化数据
	detail := &RoutePlanDetail{
		Origin:      raw.Route.Origin,
		Destination: raw.Route.Destination,
		TaxiCost:    raw.Route.TaxiCost,
	}

	for _, p := range raw.Route.Paths {
		path := pathFromDrivingPath(p)
		detail.Paths = append(detail.Paths, path)
	}

	// 推荐路线取第一条
	if len(detail.Paths) > 0 {
		detail.DistanceMeters = detail.Paths[0].Distance
		detail.DurationSeconds = detail.Paths[0].Duration
	}

	return detail, nil
}

func pathFromDrivingPath(p DrivingPath) RoutePathDetail {
	distance, _ := strconv.Atoi(p.Distance)
	duration, _ := strconv.Atoi(p.Duration)
	tolls, _ := strconv.ParseInt(p.Tolls, 10, 64)
	tollDist, _ := strconv.Atoi(p.TollDistance)
	trafficLights, _ := strconv.Atoi(p.TrafficLights)
	restriction, _ := strconv.Atoi(p.Restriction)

	path := RoutePathDetail{
		Distance:      distance,
		Duration:      duration,
		Strategy:      p.Strategy,
		Tolls:         tolls,
		TollDistance:  tollDist,
		TrafficLights: trafficLights,
		Restriction:   restriction,
	}

	// 合并 steps 的 polyline 为整条路线 polyline
	var polys []string
	for _, s := range p.Steps {
		step := stepFromDrivingStep(s)
		path.Steps = append(path.Steps, step)
		if s.Polyline != "" {
			polys = append(polys, s.Polyline)
		}
	}
	path.Polyline = strings.Join(polys, ";")

	return path
}

func stepFromDrivingStep(s DrivingStep) RouteStepDetail {
	distance, _ := strconv.Atoi(s.Distance)
	duration, _ := strconv.Atoi(s.Duration)
	return RouteStepDetail{
		Instruction:     s.Instruction,
		RoadName:        s.Road,
		RoadNumber:      s.RoadNumber,
		Distance:        distance,
		Duration:        duration,
		Polyline:        s.Polyline,
		Action:          strings.Join(s.Action, ";"),
		AssistantAction: strings.Join(s.AssistantAction, ";"),
		Orientation:     s.Orientation,
		Tolls:           s.Tolls,
		TollRoad:        strings.Join(s.TollRoad, ";"),
	}
	
}

// ---------- 批量距离测量（司机接驾距离匹配） ----------

// DistanceMeasure 测量多个点到目标点的距离
//   - origins: "lng1,lat1|lng2,lat2|..." 最多支持100个
//   - dest: "lng,lat"
//   - measureType: 0-直线距离 1-驾车导航距离
func (c *AmapClient) DistanceMeasure(ctx context.Context, origins, dest string, measureType int) ([]DistanceResult, error) {
	params := url.Values{}
	params.Add("key", c.key)
	params.Add("origins", origins)
	params.Add("destination", dest)
	params.Add("type", strconv.Itoa(measureType))
	params.Add("output", "json")

	reqURL := fmt.Sprintf("%s?%s", DistanceMeasureURL, params.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求高德失败: %w", err)
	}
	defer resp.Body.Close()

	var raw DistanceResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if raw.Status != "1" {
		return nil, fmt.Errorf("高德距离测量API错误: %s", raw.Info)
	}

	return raw.Results, nil
}

// ---------- 周边POI搜索 ----------

// AroundSearch 周边POI搜索（用于地标确认等）
func (c *AmapClient) AroundSearch(ctx context.Context, location string, radius int, keywords string, page, pageSize int) (*AroundSearchResponse, error) {
	params := url.Values{}
	params.Add("key", c.key)
	params.Add("location", location)
	params.Add("radius", strconv.Itoa(radius))
	params.Add("keywords", keywords)
	params.Add("offset", strconv.Itoa(pageSize))
	params.Add("page", strconv.Itoa(page))
	params.Add("extensions", "base")

	reqURL := fmt.Sprintf("%s?%s", PlaceSearchURL, params.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求高德失败: %w", err)
	}
	defer resp.Body.Close()

	var raw AroundSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	return &raw, nil
}

// ---------- 工具函数 ----------

// CalcStraightDistance 计算两点间直线距离(Haversine公式)
func CalcStraightDistance(lng1, lat1, lng2, lat2 float64) float64 {
	R := 6371000.0 // 地球半径(米)

	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}
