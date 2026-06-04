package pkg

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
)

/*
	图片文字识别
*/

// BaiduOCRResponse,WordsResultItem,接收百度官网返回参数
type BaiduOCRResponse struct {
	WordsResult    []WordsResultItem `json:"words_result"`
	WordsResultNum int               `json:"words_result_num"`
	LogID          int64             `json:"log_id"`
}

// WordsResultItem 单条识别结果的结构
type WordsResultItem struct {
	Words string `json:"words"`
}

const API_KEY = "AoKwHXGhqbO5FtUnJXyuosQp"
const SECRET_KEY = "oTE1j3EDpyxIv3ABhtj89MqPQwXygPJi"

// 接受图片并识别返回
func Text(c *gin.Context) (*BaiduOCRResponse, error) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return nil, err
	}
	file, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	imageBase64 := base64.StdEncoding.EncodeToString(fileBytes)

	urls := "https://aip.baidubce.com/rest/2.0/ocr/v1/general_basic?access_token=" + GetAccessToken()
	//payload := strings.NewReader("url=https%3A%2F%2Fbaidu-ai.bj.bcebos.com%2Focr%2Fgeneral.png&detect_direction=false&detect_language=false&paragraph=false&probability=false")
	data := url.Values{}
	data.Set("image", imageBase64)
	data.Set("detect_direction", "false")
	data.Set("detect_language", "false")
	data.Set("paragraph", "false")
	payload := strings.NewReader(data.Encode())
	client := &http.Client{}
	req, err := http.NewRequest("POST", urls, payload)

	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Add("Accept", "application/json")

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	defer res.Body.Close()

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	fmt.Println(string(body))
	var lists BaiduOCRResponse
	json.Unmarshal(body, &lists)
	return &lists, nil
}

/**
 * 使用 AK，SK 生成鉴权签名（Access Token）
 * @return string 鉴权签名信息（Access Token）
 */
func GetAccessToken() string {
	url := "https://aip.baidubce.com/oauth/2.0/token"
	postData := fmt.Sprintf("grant_type=client_credentials&client_id=%s&client_secret=%s", API_KEY, SECRET_KEY)
	resp, err := http.Post(url, "application/x-www-form-urlencoded", strings.NewReader(postData))
	if err != nil {
		fmt.Println(err)
		return ""
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	accessTokenObj := map[string]any{}
	_ = json.Unmarshal([]byte(body), &accessTokenObj)
	return accessTokenObj["access_token"].(string)
}
