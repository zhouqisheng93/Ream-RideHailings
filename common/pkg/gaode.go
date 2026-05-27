package pkg

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	// 高德地图 API 地址
	GeoCodeURL     = "https://restapi.amap.com/v3/geocode/geo"   // 地理编码
	ReGeoCodeURL   = "https://restapi.amap.com/v3/geocode/regeo" // 逆地理编码
	PlaceSearchURL = "https://restapi.amap.com/v3/place/around"  // 周边搜索
	PlaceTextURL   = "https://restapi.amap.com/v3/place/text"    // 关键字搜索
)

// 封装的高德客户端
type AmapClient struct {
	key        string       // 你的高德地图 Web 服务 API Key
	httpClient *http.Client // HTTP 客户端
}

// NewAmapClient 创建高德地图客户端
func NewAmapClient(apiKey string) *AmapClient {
	return &AmapClient{
		key: apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second, // 超时 10 秒
		},
	}
}

// GeoCode 地理编码：地址 → 经纬度
// address: 地址文本（如 "北京市朝阳区XX大街"）
// city: 城市（可选，提高解析准确率，不传则填 ""）
func (c *AmapClient) GeoCode(address, city string) (float64, float64, error) {
	// 1. 拼接请求参数
	params := url.Values{}
	params.Add("key", c.key)
	params.Add("address", address)
	if city != "" {
		params.Add("city", city)
	}
	params.Add("output", "json")

	// 2. 构造请求 URL
	reqURL := fmt.Sprintf("https://restapi.amap.com/v3/geocode/geo?%s", params.Encode())

	// 3. 发送 HTTP 请求
	resp, err := c.httpClient.Get(reqURL)
	if err != nil {
		return 0, 0, fmt.Errorf("请求高德地图失败: %w", err)
	}
	defer resp.Body.Close()

	// 4. 读取响应内容
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, 0, fmt.Errorf("读取响应失败: %w", err)
	}

	// 5. 解析 JSON 响应
	var result struct {
		Status   string `json:"status"`
		Info     string `json:"info"`
		Geocodes []struct {
			Location string `json:"location"` // 格式: "经度,纬度"
		} `json:"geocodes"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return 0, 0, fmt.Errorf("解析响应失败: %w", err)
	}

	// 6. 检查响应状态
	if result.Status != "1" || len(result.Geocodes) == 0 {
		return 0, 0, fmt.Errorf("高德地图 API 错误: %s, 响应内容: %s", result.Info, string(body))
	}

	// 7. 解析经纬度（"116.403874,39.914885" → 拆成 lng 和 lat）
	var lng, lat float64
	_, err = fmt.Sscanf(result.Geocodes[0].Location, "%f,%f", &lng, &lat)
	if err != nil {
		return 0, 0, fmt.Errorf("解析经纬度失败: %w", err)
	}

	return lng, lat, nil
}

// RoutePlan 驾车路线规划，返回距离(米)、时间(秒)
func (c *AmapClient) RoutePlan(ctx context.Context, origin, destination string) (int, int, error) {
	params := url.Values{}
	params.Add("key", c.key)
	params.Add("origin", origin)
	params.Add("destination", destination)
	params.Add("output", "json")
	params.Add("strategy", "0") // 策略：0-速度优先

	reqURL := fmt.Sprintf("https://restapi.amap.com/v3/direction/driving?%s", params.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return 0, 0, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()

	var result struct {
		Status string `json:"status"`
		Route  struct {
			Paths []struct {
				Distance string `json:"distance"`
				Duration string `json:"duration"`
			} `json:"paths"`
		} `json:"route"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, 0, err
	}

	if result.Status != "1" || len(result.Route.Paths) == 0 {
		return 0, 0, fmt.Errorf("高德API错误")
	}

	path := result.Route.Paths[0]
	var distance, duration int
	fmt.Sscanf(path.Distance, "%d", &distance)
	fmt.Sscanf(path.Duration, "%d", &duration)

	return distance, duration, nil
}
