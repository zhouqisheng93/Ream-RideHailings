package pkg

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
)

func ReverseGeocoding(address string) string {
	ak := "oOK8yZbJQxJ0xFQvAyjSk4AhSiDmBRfj"
	y, x := Geocoding(address)
	location := fmt.Sprintf("%v,%v", y, x)

	// 服务地址
	host := "https://api.map.baidu.com"

	// 接口地址
	uri := "/reverse_geocoding/v3/"

	// 设置请求参数
	params := url.Values{
		"ak":             []string{ak},
		"output":         []string{"json"},
		"coordtype":      []string{"bd09ll"},
		"extensions_poi": []string{"1"},
		"location":       []string{location},
	}

	// 发起请求
	request, err := url.Parse(host + uri + "?" + params.Encode())
	if nil != err {
		fmt.Printf("host error: %v", err)
		return ""
	}

	resp, err1 := http.Get(request.String())
	fmt.Printf("url: %s\n", request.String())
	defer resp.Body.Close()
	if err1 != nil {
		fmt.Printf("request error: %v", err1)
		return ""
	}
	body, err2 := ioutil.ReadAll(resp.Body)
	if err2 != nil {
		fmt.Printf("response error: %v", err2)
	}

	var item T3

	err = json.Unmarshal(body, &item)
	if err != nil {
		fmt.Printf("JSON数据解析失败: %v", err)
	}

	return item.Result.AddressComponent.District
}

type T3 struct {
	Status int `json:"status"`
	Result struct {
		Location struct {
			Lng float64 `json:"lng"`
			Lat float64 `json:"lat"`
		} `json:"location"`
		FormattedAddress string `json:"formatted_address"`
		Edz              struct {
			Name string `json:"name"`
		} `json:"edz"`
		Business     string `json:"business"`
		BusinessInfo []struct {
			Name     string `json:"name"`
			Location struct {
				Lng float64 `json:"lng"`
				Lat float64 `json:"lat"`
			} `json:"location"`
			Adcode    int    `json:"adcode"`
			Distance  int    `json:"distance"`
			Direction string `json:"direction"`
		} `json:"business_info"`
		AddressComponent struct {
			Country         string `json:"country"`
			CountryCode     int    `json:"country_code"`
			CountryCodeIso  string `json:"country_code_iso"`
			CountryCodeIso2 string `json:"country_code_iso2"`
			Province        string `json:"province"`
			City            string `json:"city"`
			CityLevel       int    `json:"city_level"`
			District        string `json:"district"`
			Town            string `json:"town"`
			TownCode        string `json:"town_code"`
			Distance        string `json:"distance"`
			Direction       string `json:"direction"`
			Adcode          string `json:"adcode"`
			Street          string `json:"street"`
			StreetNumber    string `json:"street_number"`
		} `json:"addressComponent"`
		Pois                []interface{} `json:"pois"`
		Roads               []interface{} `json:"roads"`
		PoiRegions          []interface{} `json:"poiRegions"`
		SematicDescription  string        `json:"sematic_description"`
		FormattedAddressPoi string        `json:"formatted_address_poi"`
		CityCode            int           `json:"cityCode"`
	} `json:"result"`
}
