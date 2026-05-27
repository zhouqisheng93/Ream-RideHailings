package pkg

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type Config struct {
	ApiKey    string
	SecretKey string
	BaseURL   string
	GroupID   string
	AppId     string
}

type BaiduFaceClient struct {
	config     Config
	httpClient *http.Client
	token      string
	tokenExp   time.Time
	tokenLock  sync.Mutex
}

func NewBaiduFaceClient(config Config) *BaiduFaceClient {
	return &BaiduFaceClient{
		config: config,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *BaiduFaceClient) GetAccessToken() (string, error) {
	c.tokenLock.Lock()
	defer c.tokenLock.Unlock()

	if c.token != "" && time.Now().Before(c.tokenExp.Add(-5*time.Second)) {
		return c.token, nil
	}

	url := fmt.Sprintf("%s/oauth/2.0/token", c.config.BaseURL)
	postData := fmt.Sprintf("grant_type=client_credentials&client_id=%s&client_secret=%s",
		c.config.ApiKey, c.config.SecretKey)

	req, err := http.NewRequest("POST", url, bytes.NewBufferString(postData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	var tokenObj map[string]any
	if err := json.Unmarshal(body, &tokenObj); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	newToken, ok := tokenObj["access_token"].(string)
	if !ok {
		return "", fmt.Errorf("access_token不存在或类型错误")
	}

	expiresIn, ok := tokenObj["expires_in"].(float64)
	if !ok {
		expiresIn = 3600
	}

	c.token = newToken
	c.tokenExp = time.Now().Add(time.Duration(expiresIn) * time.Second)
	return newToken, nil
}

func GetFileContentAsBase64(path string) (string, error) {
	srcByte, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("读取文件失败: %w", err)
	}
	return base64.StdEncoding.EncodeToString(srcByte), nil
}

func validateImage(imageBase64 string) error {
	if len(imageBase64) > 3*1024*1024 {
		return fmt.Errorf("图片过大，超过2MB限制")
	}
	if _, err := base64.StdEncoding.DecodeString(imageBase64); err != nil {
		return fmt.Errorf("图片base64格式无效: %w", err)
	}
	return nil
}

type faceAddRequest struct {
	Image     string `json:"image"`
	ImageType string `json:"image_type"`
	GroupID   string `json:"group_id"`
	UserID    string `json:"user_id"`
}

type baiduAPIResponse struct {
	ErrorCode int                    `json:"error_code"`
	ErrorMsg  string                 `json:"error_msg"`
	Result    map[string]interface{} `json:"result"`
}

func (c *BaiduFaceClient) BaiDuFaceAdd(imageBase64 string) error {
	if err := validateImage(imageBase64); err != nil {
		return fmt.Errorf("图片校验失败: %w", err)
	}

	token, err := c.GetAccessToken()
	if err != nil {
		return fmt.Errorf("获取token失败: %w", err)
	}

	url := fmt.Sprintf("%s/rest/2.0/face/v3/faceset/user/add?access_token=%s", c.config.BaseURL, token)

	reqBody := faceAddRequest{
		Image:     imageBase64,
		ImageType: "BASE64",
		GroupID:   c.config.GroupID,
		UserID:    c.config.AppId,
	}
	jsonPayload, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("构造请求体失败: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %w", err)
	}

	var apiResp baiduAPIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if apiResp.ErrorCode != 0 {
		return fmt.Errorf("API错误: %s (错误码: %d)", apiResp.ErrorMsg, apiResp.ErrorCode)
	}

	log.Printf("人脸添加成功，face_token: %v", apiResp.Result["face_token"])
	return nil
}
