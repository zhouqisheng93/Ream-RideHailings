package pkg

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"taxi25k/common/config"
)

// QiniuUploadResp 七牛云上传响应
type QiniuUploadResp struct {
	Key    string `json:"key"`
	Hash   string `json:"hash"`
	Bucket string `json:"bucket"`
}

// QiniuUploader 七牛云文件上传工具
type QiniuUploader struct {
	accessKey string
	secretKey string
	bucket    string
	domain    string
	client    *http.Client
}

// NewQiniuUploader 创建七牛云上传实例
func NewQiniuUploader() *QiniuUploader {
	return &QiniuUploader{
		accessKey: config.ConfigData.QiNiuYun.AccessKey,
		secretKey: config.ConfigData.QiNiuYun.SecretKey,
		bucket:    config.ConfigData.QiNiuYun.Bucket,
		domain:    config.ConfigData.QiNiuYun.Url,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// generateUploadToken 生成七牛云上传凭证（简单版）
func (u *QiniuUploader) generateUploadToken(key string) string {
	// 构造 putPolicy
	putPolicy := map[string]interface{}{
		"scope":    u.bucket + ":" + key,
		"deadline": time.Now().Add(1 * time.Hour).Unix(),
	}
	policyJSON, _ := json.Marshal(putPolicy)
	encodedPolicy := base64.URLEncoding.EncodeToString(policyJSON)

	// HMAC-SHA1 签名
	mac := hmac.New(sha1.New, []byte(u.secretKey))
	mac.Write([]byte(encodedPolicy))
	sign := base64.URLEncoding.EncodeToString(mac.Sum(nil))

	return u.accessKey + ":" + sign + ":" + encodedPolicy
}

// UploadFile 上传文件到七牛云
// fileHeader: 上传的文件头
// key: 七牛云存储路径（如 "documents/driver_123/driver_license_2026.jpg"）
// 返回文件的完整访问URL
func (u *QiniuUploader) UploadFile(fileHeader *multipart.FileHeader, key string) (string, error) {
	file, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	return u.UploadReader(file, key)
}

// UploadReader 上传文件流到七牛云
func (u *QiniuUploader) UploadReader(reader io.Reader, key string) (string, error) {
	uploadToken := u.generateUploadToken(key)

	// 构造multipart/form-data表单
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// token字段
	_ = writer.WriteField("token", uploadToken)

	// key字段
	_ = writer.WriteField("key", key)

	// file字段
	part, err := writer.CreateFormFile("file", key)
	if err != nil {
		return "", fmt.Errorf("创建form字段失败: %w", err)
	}
	if _, err := io.Copy(part, reader); err != nil {
		return "", fmt.Errorf("写入文件数据失败: %w", err)
	}

	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("关闭writer失败: %w", err)
	}

	// 发送POST请求到七牛云上传API
	req, err := http.NewRequest("POST", "https://up-z2.qiniup.com", body)

	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := u.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("上传到七牛云失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("七牛云返回错误 (%d): %s", resp.StatusCode, string(respBody))
	}

	var uploadResp QiniuUploadResp
	if err := json.Unmarshal(respBody, &uploadResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	// 返回文件的完整访问URL
	fileURL := u.domain + uploadResp.Key
	return fileURL, nil
}
