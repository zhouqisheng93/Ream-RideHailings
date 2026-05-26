package pkg

import (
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

//// Client 高德地图客户端
//type Client struct {
//	Key        string // 高德地图 API Key
//	HttpClient *http.Client
//}
//
//// NewClient 创建高德地图客户端
//// key: 高德开放平台申请的 API Key
//func NewClient(key string) *Client {
//	return &Client{
//		Key: key,
//		HttpClient: &http.Client{
//			Timeout: 10 * time.Second,
//		},
//	}
//}
//
//// GeoCodeRequest 地理编码请求
//type GeoCodeRequest struct {
//	Address string // 地址（如：北京市朝阳区阜通东大街6号）
//	City    string // 城市（如：北京）
//}
//
//// GeoCodeResponse 地理编码响应
//type GeoCodeResponse struct {
//	Status   string    `json:"status"`
//	Info     string    `json:"info"`
//	Count    int       `json:"count"`
//	Geocodes []Geocode `json:"geocodes"`
//}
//
//// Geocode 地理编码结果
//type Geocode struct {
//	Province string `json:"province"` // 省
//	City     string `json:"city"`     // 城市
//	District string `json:"district"` // 区县
//	Street   string `json:"street"`   // 街道
//	Number   string `json:"number"`   // 门牌号
//	Location string `json:"location"` // 经纬度（格式：经度,纬度）
//}
//
//// GetLocation 解析经纬度
//// 返回：经度, 纬度, 错误
//func (g *Geocode) GetLocation() (float64, float64, error) {
//	var lng, lat float64
//	_, err := fmt.Sscanf(g.Location, "%f,%f", &lng, &lat)
//	return lng, lat, err
//}
//
//// GeoCode 地理编码：将地址转换为经纬度
//// address: 地址，如"北京市朝阳区阜通东大街6号"
//// city: 城市，如"北京"
//func (c *Client) GeoCode(address, city string) (*GeoCodeResponse, error) {
//	params := url.Values{}
//	params.Add("key", c.Key)
//	params.Add("address", address)
//	params.Add("city", city)
//	params.Add("output", "json")
//
//	resp, err := c.HttpClient.Get(GeoCodeURL + "?" + params.Encode())
//	if err != nil {
//		return nil, err
//	}
//	defer resp.Body.Close()
//
//	body, err := io.ReadAll(resp.Body)
//	if err != nil {
//		return nil, err
//	}
//
//	var result GeoCodeResponse
//	if err := json.Unmarshal(body, &result); err != nil {
//		return nil, err
//	}
//
//	if result.Status != "1" {
//		return nil, fmt.Errorf("高德API错误: %s", result.Info)
//	}
//
//	return &result, nil
//}
//
//// ReGeoCodeRequest 逆地理编码请求
//type ReGeoCodeRequest struct {
//	Location string // 经纬度（格式：经度,纬度）
//	Radius   int    // 半径（米），默认1000
//	Output   string // 输出格式，默认为JSON
//}
//
//// ReGeoCodeResponse 逆地理编码响应
//type ReGeoCodeResponse struct {
//	Status    string    `json:"status"`
//	InfoCode  string    `json:"infocode"`
//	Province  string    `json:"province"` // 省份
//	City      string    `json:"city"`     // 城市
//	District  string    `json:"district"` // 区县
//	Street    string    `json:"street"`   // 街道
//	Number    string    `json:"number"`   // 门牌号
//	POIs      string    `json:"pois"`     // 附近POI信息
//	Regeocode Regeocode `json:"regeocode"`
//}
//
//// Regeocode 逆地理编码结果
//type Regeocode struct {
//	AddressComponent AddressComponent `json:"addressComponent"`
//	FormattedAddress string           `json:"formatted_address"`
//}
//
//// AddressComponent 地址组成
//type AddressComponent struct {
//	Province string `json:"province"`
//	City     string `json:"city"`
//	District string `json:"district"`
//	Street   string `json:"street"`
//	Number   string `json:"number"`
//}
//
//// ReGeoCode 逆地理编码：将经纬度转换为地址
//// location: 经纬度，格式"经度,纬度"，如"116.473988,39.990145"
//func (c *Client) ReGeoCode(location string) (*ReGeoCodeResponse, error) {
//	params := url.Values{}
//	params.Add("key", c.Key)
//	params.Add("location", location)
//	params.Add("radius", "1000")
//	params.Add("output", "json")
//
//	resp, err := c.HttpClient.Get(ReGeoCodeURL + "?" + params.Encode())
//	if err != nil {
//		return nil, err
//	}
//	defer resp.Body.Close()
//
//	body, err := io.ReadAll(resp.Body)
//	if err != nil {
//		return nil, err
//	}
//
//	var result ReGeoCodeResponse
//	if err := json.Unmarshal(body, &result); err != nil {
//		return nil, err
//	}
//
//	if result.Status != "1" {
//		return nil, fmt.Errorf("高德API错误: %s", result.InfoCode)
//	}
//
//	return &result, nil
//}
//
//// PlaceSearchRequest 地点搜索请求
//type PlaceSearchRequest struct {
//	Keywords  string // 关键字
//	Types     string // 类型（如：商务住宅|写字楼的数字）
//	City      string // 城市
//	CityLimit bool   // 是否仅返回指定城市数据
//	Radius    int    // 搜索半径（米）
//	Page      int    // 页码
//	Offset    int    // 每页数量
//}
//
//// PlaceSearchResponse 地点搜索响应
//type PlaceSearchResponse struct {
//	Status     string      `json:"status"`
//	Info       string      `json:"info"`
//	Count      string      `json:"count"` // 改成 string
//	POIs       []POI       `json:"pois"`
//	Suggestion *Suggestion `json:"suggestion"`
//}
//
//// POI 地点信息
//type POI struct {
//	ID       string      `json:"id"`       // POI唯一标识
//	Name     string      `json:"name"`     // 名称
//	Type     string      `json:"type"`     // 类型
//	TypeCode string      `json:"typecode"` // 类型编码
//	Address  string      `json:"address"`  // 地址
//	Location string      `json:"location"` // 经纬度
//	Distance interface{} `json:"distance"` // 距离（可能是字符串或数字）
//	District string      `json:"district"` // 所在区域
//}
//
//// Suggestion 搜索建议
//type Suggestion struct {
//	Keywords []string `json:"keywords"`
//	Cities   []City   `json:"cities"`
//}
//
//// City 城市信息
//type City struct {
//	Name     string `json:"name"`
//	Num      string `json:"num"`
//	CityCode string `json:"citycode"`
//	AdCode   string `json:"adcode"`
//}
//
//// PlaceSearch 关键字搜索
//// keywords: 搜索关键字，如"餐厅""酒店""写字楼"
//func (c *Client) PlaceSearch(req *PlaceSearchRequest) (*PlaceSearchResponse, error) {
//	params := url.Values{}
//	params.Add("key", c.Key)
//	params.Add("keywords", req.Keywords)
//	params.Add("city", req.City)
//	params.Add("citylimit", fmt.Sprintf("%t", req.CityLimit))
//
//	if req.Types != "" {
//		params.Add("types", req.Types)
//	}
//	if req.Radius > 0 {
//		params.Add("radius", fmt.Sprintf("%d", req.Radius))
//	}
//	if req.Page > 0 {
//		params.Add("page", fmt.Sprintf("%d", req.Page))
//	}
//	if req.Offset > 0 {
//		params.Add("offset", fmt.Sprintf("%d", req.Offset))
//	} else {
//		params.Add("offset", "20")
//	}
//
//	params.Add("output", "json")
//
//	resp, err := c.HttpClient.Get(PlaceTextURL + "?" + params.Encode())
//	if err != nil {
//		return nil, err
//	}
//	defer resp.Body.Close()
//
//	body, err := io.ReadAll(resp.Body)
//	if err != nil {
//		return nil, err
//	}
//
//	var result PlaceSearchResponse
//	if err := json.Unmarshal(body, &result); err != nil {
//		return nil, err
//	}
//
//	if result.Status != "1" {
//		return nil, fmt.Errorf("高德API错误: %s", result.Info)
//	}
//
//	return &result, nil
//}
//
//// AroundSearch 周边搜索
//// location: 中心点经纬度，格式"经度,纬度"
//func (c *Client) AroundSearch(keywords, location, city string, radius int) (*PlaceSearchResponse, error) {
//	params := url.Values{}
//	params.Add("key", c.Key)
//	params.Add("keywords", keywords)
//	params.Add("location", location)
//	params.Add("city", city)
//
//	if radius > 0 {
//		params.Add("radius", fmt.Sprintf("%d", radius))
//	} else {
//		params.Add("radius", "3000") // 默认3公里
//	}
//
//	params.Add("offset", "20")
//	params.Add("output", "json")
//
//	resp, err := c.HttpClient.Get(PlaceSearchURL + "?" + params.Encode())
//	if err != nil {
//		return nil, err
//	}
//	defer resp.Body.Close()
//
//	body, err := io.ReadAll(resp.Body)
//	if err != nil {
//		return nil, err
//	}
//
//	var result PlaceSearchResponse
//	if err := json.Unmarshal(body, &result); err != nil {
//		return nil, err
//	}
//
//	if result.Status != "1" {
//		return nil, fmt.Errorf("高德API错误: %s", result.Info)
//	}
//
//	return &result, nil
//}
