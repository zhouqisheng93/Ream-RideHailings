package pkg

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
)

func Geocoding(address string) (float64, float64) {
	ak := "oOK8yZbJQxJ0xFQvAyjSk4AhSiDmBRfj"

	// 服务地址
	host := "https://api.map.baidu.com"

	// 接口地址
	uri := "/geocoding/v3/"

	// 设置请求参数
	params := url.Values{
		"address": []string{address},
		"output":  []string{"json"},
		"ak":      []string{ak},
	}

	// 发起请求
	request, err := url.Parse(host + uri + "?" + params.Encode())
	if nil != err {
		fmt.Printf("host error: %v", err)
		return 0, 0
	}

	resp, err1 := http.Get(request.String())
	fmt.Printf("url: %s\n", request.String())
	defer resp.Body.Close()
	if err1 != nil {
		fmt.Printf("request error: %v", err1)
		return 0, 0
	}
	body, err2 := ioutil.ReadAll(resp.Body)
	if err2 != nil {
		fmt.Printf("response error: %v", err2)
	}

	var item T2

	err = json.Unmarshal(body, &item)
	if err != nil {
		fmt.Printf("JSON数据解析失败: %v", err)
	}

	return item.Result.Location.Lat, item.Result.Location.Lng
}

type T2 struct {
	Status int `json:"status"`
	Result struct {
		Location struct {
			Lng float64 `json:"lng"` //x 经度
			Lat float64 `json:"lat"` //y 纬度
		} `json:"location"`
		Precise       int    `json:"precise"`
		Confidence    int    `json:"confidence"`
		Comprehension int    `json:"comprehension"`
		Level         string `json:"level"`
	} `json:"result"`
}
