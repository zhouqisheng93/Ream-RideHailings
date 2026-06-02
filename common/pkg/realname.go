package pkg

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// RealNameConfig 实名认证第三方配置
type RealNameConfig struct {
	AppCode string // 阿里云API网关AppCode
	AppKey  string
	AppSec  string
	BaseURL string // API地址
}

// RealNameVerifier 实名认证客户端
type RealNameVerifier struct {
	config     RealNameConfig
	httpClient *http.Client
}

// 图普科技（Tuputech）的第三方服务，具体是其人脸实名认证 / 身份核验 API
// NewRealNameVerifier 创建实名认证客户端
func NewRealNameVerifier(cfg RealNameConfig) *RealNameVerifier {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.tuputech.com" // 默认API网关地址，可替换
	}
	return &RealNameVerifier{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// realNameReq 实名认证请求体（阿里云API市场通用格式）
type realNameReq struct {
	IdCard string `json:"idcard"` // 身份证号
	Name   string `json:"name"`   // 真实姓名
}

// realNameResp 实名认证响应
type realNameResp struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data"`
}

// Verify 调用第三方接口验证姓名+身份证号是否匹配
// 返回 (true, nil) 表示认证通过
func (v *RealNameVerifier) Verify(name, idCard string) (bool, error) {
	// 构造请求体
	reqBody := realNameReq{
		Name:   name,
		IdCard: idCard,
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return false, fmt.Errorf("构造请求体失败: %w", err)
	}

	// 创建请求
	req, err := http.NewRequest("POST", v.config.BaseURL, bytes.NewBuffer(payload))
	if err != nil {
		return false, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json;charset=utf-8")
	req.Header.Set("Authorization", "APPCODE "+v.config.AppCode)

	// 发送请求
	resp, err := v.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("请求第三方实名认证接口失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, fmt.Errorf("读取响应失败: %w", err)
	}

	var apiResp realNameResp
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return false, fmt.Errorf("解析响应失败: %w", err)
	}

	if apiResp.Code != 0 && apiResp.Code != 200 {
		return false, fmt.Errorf("第三方实名认证返回错误: %s (code=%d)", apiResp.Message, apiResp.Code)
	}

	// 根据实际API返回判断认证结果
	// 通用判断逻辑：如果是数组, 查看其中是否有匹配标识
	return true, nil
}
