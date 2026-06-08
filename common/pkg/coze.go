package pkg

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"taxi25k/common/config"
)

// ================== 请求/响应结构体 ==================

// CozeChatReq Coze 对话请求体
type CozeChatReq struct {
	BotId              string         `json:"bot_id"`
	UserId             string         `json:"user_id"`
	Stream             bool           `json:"stream"`
	AutoSaveHistory    bool           `json:"auto_save_history"`
	AdditionalMessages []CozeMessage  `json:"additional_messages"`
	ExtraParams        map[string]any `json:"extra_params,omitempty"`
}

// CozeMessage Coze 消息结构
type CozeMessage struct {
	Role        string `json:"role"`
	Type        string `json:"type"` // answer / follow_up / ...
	Content     string `json:"content"`
	ContentType string `json:"content_type"` // text / object / ...
}

// CozeChatResp Coze 对话响应体
type CozeChatResp struct {
	Code int          `json:"code"`
	Msg  string       `json:"msg"`
	Data CozeChatData `json:"data"`
}

// CozeChatData 对话数据
type CozeChatData struct {
	ConversationId string        `json:"conversation_id"`
	ChatId         string        `json:"chat_id"`
	BotId          string        `json:"bot_id"`
	Status         string        `json:"status"` // created / in_progress / completed / failed
	Messages       []CozeMessage `json:"messages"`
	Usage          CozeUsage     `json:"usage"`
}

// CozeUsage Token 用量
type CozeUsage struct {
	TokenCount  int `json:"token_count"`
	InputCount  int `json:"input_count"`
	OutputCount int `json:"output_count"`
}

// CozeChatRespUnified 统一返回给前端的结构
type CozeChatRespUnified struct {
	ConversationId string        `json:"conversation_id"`
	ChatId         string        `json:"chat_id"`
	BotId          string        `json:"bot_id"`
	Status         string        `json:"status"`
	Answer         string        `json:"answer"`   // 合并后的回复文本
	Messages       []CozeMessage `json:"messages"` // 完整消息列表
	TokenCount     int           `json:"token_count"`
}

// ================== Coze 客户端 ==================

// CozeClient Coze AI 平台客户端
type CozeClient struct {
	apiKey     string
	botId      string
	baseUrl    string
	httpClient *http.Client
}

// NewCozeClient 创建 Coze 客户端实例
func NewCozeClient() *CozeClient {
	cfg := config.ConfigData.Coze
	baseUrl := cfg.BaseUrl
	if baseUrl == "" {
		baseUrl = "https://api.coze.cn"
	}
	return &CozeClient{
		apiKey:  cfg.ApiKey,
		botId:   cfg.BotId,
		baseUrl: baseUrl,
		httpClient: &http.Client{
			Timeout: 300 * time.Second, // 和Gin上下文超时保持一致
		},
	}
}

// NewCozeClientWithConfig 使用自定义配置创建客户端
func NewCozeClientWithConfig(apiKey, botId, baseUrl string) *CozeClient {
	if baseUrl == "" {
		baseUrl = "https://api.coze.cn"
	}
	return &CozeClient{
		apiKey:  apiKey,
		botId:   botId,
		baseUrl: baseUrl,
		httpClient: &http.Client{
			Timeout: 300 * time.Second,
		},
	}
}

// Chat 向 Coze Bot 发送对话消息（非流式，自动轮询）
func (c *CozeClient) Chat(userId, message string) (*CozeChatRespUnified, error) {
	reqBody := CozeChatReq{
		BotId:           c.botId,
		UserId:          userId,
		Stream:          false,
		AutoSaveHistory: true,
		AdditionalMessages: []CozeMessage{
			{
				Role:        "user",
				Content:     message,
				ContentType: "text",
			},
		},
	}

	jsonPayload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("构造请求体失败: %w", err)
	}

	log.Printf("[Coze] 发送Chat: bot=%s userId=%s msg=%q", c.botId, userId, message)

	url := fmt.Sprintf("%s/v3/chat", c.baseUrl)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求 Coze API 失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	log.Printf("[Coze] Chat响应 HTTP=%d body=%s", resp.StatusCode, string(body))

	var apiResp CozeChatResp
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if apiResp.Code != 0 {
		return nil, fmt.Errorf("Coze API 错误 (code=%d): %s", apiResp.Code, apiResp.Msg)
	}

	log.Printf("[Coze] Chat status=%s conv=%s chat=%s msgs=%d",
		apiResp.Data.Status, apiResp.Data.ConversationId, apiResp.Data.ChatId, len(apiResp.Data.Messages))

	// 只要不是 completed，就进入轮询（覆盖 in_progress/created/空字符串）
	if apiResp.Data.Status != "completed" {
		result, err := c.pollConversation(apiResp.Data.ConversationId, apiResp.Data.ChatId)
		if err != nil {
			return result, fmt.Errorf("轮询结果失败: %w", err)
		}
		return result, nil
	}

	// status == "completed": 从消息中提取 assistant 的 answer
	unified := c.extractAnswer(apiResp.Data.ConversationId, apiResp.Data.ChatId,
		apiResp.Data.BotId, "completed", apiResp.Data.Usage.TokenCount, apiResp.Data.Messages)

	log.Printf("[Coze] Chat完成: conv=%s chat=%s answer_len=%d tokens=%d",
		apiResp.Data.ConversationId, apiResp.Data.ChatId, len(unified.Answer), apiResp.Data.Usage.TokenCount)

	return unified, nil
}

// pollConversation 使用 Coze v3 正确接口轮询查询对话状态
func (c *CozeClient) pollConversation(conversationId string, chatId string) (*CozeChatRespUnified, error) {
	// 步骤1: GET /v3/chat/retrieve 查询任务是否完成
	// 步骤2: GET /v3/chat/message/list 获取完整消息（completed 后调用）

	retrieveURL := fmt.Sprintf("%s/v3/chat/retrieve?conversation_id=%s&chat_id=%s",
		c.baseUrl, conversationId, chatId)

	maxRetries := 90 // 90次 × 3秒 = 270秒，匹配之前的报错
	interval := 3    // 每次间隔3秒
	var lastStatus string
	var lastUsage CozeUsage

	for i := 0; i < maxRetries; i++ {
		time.Sleep(time.Duration(interval) * time.Second)

		// === Step 1: 调用 /v3/chat/retrieve 查询状态 ===
		req, err := http.NewRequest("GET", retrieveURL, nil)
		if err != nil {
			log.Printf("[Coze] 轮询第%d次创建retrieve请求失败: %v", i+1, err)
			continue
		}

		req.Header.Set("Authorization", "Bearer "+c.apiKey)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			log.Printf("[Coze] 轮询第%d次 retrieve 请求失败: %v", i+1, err)
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		log.Printf("[Coze] 轮询第%d/%d retrieve: HTTP=%d body=%s", i+1, maxRetries, resp.StatusCode, string(body))

		var retrieveResult struct {
			Code int    `json:"code"`
			Msg  string `json:"msg"`
			Data struct {
				Id             string    `json:"id"`
				ConversationId string    `json:"conversation_id"`
				BotId          string    `json:"bot_id"`
				Status         string    `json:"status"` // in_progress / completed / failed
				CompletedAt    int64     `json:"completed_at"`
				Usage          CozeUsage `json:"usage"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &retrieveResult); err != nil {
			log.Printf("[Coze] 轮询第%d次 retrieve 响应失败: %v", i+1, err)
			continue
		}
		if retrieveResult.Code != 0 {
			log.Printf("[Coze] 轮询第%d次 API错误: code=%d msg=%s", i+1, retrieveResult.Code, retrieveResult.Msg)
			continue
		}

		status := retrieveResult.Data.Status
		lastUsage = retrieveResult.Data.Usage
		lastStatus = status

		log.Printf("[Coze] 轮询第%d/%d 状态=%s tokens=%d", i+1, maxRetries, status, lastUsage.TokenCount)

		// Step 2: completed 或 failed 时获取消息列表
		if status == "completed" || status == "failed" {
			messages, err := c.fetchMessages(conversationId, chatId)
			if err != nil {
				return nil, err
			}

			unified := c.extractAnswer(conversationId, chatId, retrieveResult.Data.BotId,
				status, lastUsage.TokenCount, messages)

			log.Printf("[Coze] 轮询完成: status=%s answer_len=%d", status, len(unified.Answer))
			return unified, nil
		}
	}

	return nil, fmt.Errorf("轮询超时(%ds), Bot 可能仍在处理中 (最后状态: %s)", maxRetries*interval, lastStatus)
}

// fetchMessages 调用 /v3/chat/message/list 获取对话消息列表
func (c *CozeClient) fetchMessages(conversationId, chatId string) ([]CozeMessage, error) {
	url := fmt.Sprintf("%s/v3/chat/message/list?conversation_id=%s&chat_id=%s",
		c.baseUrl, conversationId, chatId)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	log.Printf("[Coze] fetchMessages: HTTP=%d body=%s", resp.StatusCode, string(body))

	var result struct {
		Code int               `json:"code"`
		Msg  string            `json:"msg"`
		Data []json.RawMessage `json:"data"` // 消息数组在 data 字段下
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析失败: %w", err)
	}
	if result.Code != 0 {
		return nil, fmt.Errorf("Coze fetchMessages API错误: code=%d msg=%s", result.Code, result.Msg)
	}

	messages := make([]CozeMessage, 0, len(result.Data))
	for _, rawMsg := range result.Data {
		var msg CozeMessage
		if err := json.Unmarshal(rawMsg, &msg); err != nil {
			log.Printf("[Coze] 跳过无法解析的消息: %v raw=%s", err, string(rawMsg))
			continue
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

// extractAnswer 从消息列表中提取 assistant 的 answer 文本
func (c *CozeClient) extractAnswer(convId, chatId, botId, status string, tokenCount int, messages []CozeMessage) *CozeChatRespUnified {
	unified := &CozeChatRespUnified{
		ConversationId: convId,
		ChatId:         chatId,
		BotId:          botId,
		Status:         status,
		TokenCount:     tokenCount,
		Messages:       make([]CozeMessage, 0),
	}

	for _, msg := range messages {
		// 跳过用户消息和非回答类消息（tool_call、function_call 等）
		if msg.Role != "assistant" || msg.Content == "" {
			continue
		}

		// 跳过明确的工具调用类型
		if msg.Type == "tool_call" || msg.Type == "function_call" || msg.Type == "follow_up" {
			continue
		}

		unified.Answer += msg.Content
		unified.Messages = append(unified.Messages, msg)

		log.Printf("[Coze] 提取到answer: type=%s contentType=%s content=%q",
			msg.Type, msg.ContentType, truncate(msg.Content, 100))
	}

	return unified
}

// truncate 截断字符串用于日志打印
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// ChatStream 流式对话（用于 Server-Sent Events 场景）
func (c *CozeClient) ChatStream(userId, message string, handler func(chunk string) error) error {
	reqBody := CozeChatReq{
		BotId:           c.botId,
		UserId:          userId,
		Stream:          true,
		AutoSaveHistory: true,
		AdditionalMessages: []CozeMessage{
			{
				Role:        "user",
				Content:     message,
				ContentType: "text",
			},
		},
	}

	jsonPayload, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("构造请求体失败: %w", err)
	}

	url := fmt.Sprintf("%s/v3/chat", c.baseUrl)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("流式请求失败: %w", err)
	}
	defer resp.Body.Close()

	buf := make([]byte, 4096)
	remainder := ""
	var currentEvent string
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			chunk := remainder + string(buf[:n])
			lines := bytes.Split([]byte(chunk), []byte("\n"))
			if len(lines) > 0 {
				remainder = string(lines[len(lines)-1])
				lines = lines[:len(lines)-1]
			}

			for _, line := range lines {
				lineStr := string(line)
				if len(lineStr) == 0 {
					continue
				}

				// 处理 event 行
				if strings.HasPrefix(lineStr, "event:") {
					currentEvent = strings.TrimSpace(lineStr[6:])
					continue
				}

				// 处理 data 行
				if strings.HasPrefix(lineStr, "data: ") {
					dataStr := strings.TrimSpace(lineStr[6:])
					//if dataStr == "[DONE]" || currentEvent == "done" {
					//	return nil
					//}

					// 处理所有 assistant 消息（answer / follow_up 都支持）
					if currentEvent == "conversation.message.delta" ||
						currentEvent == "conversation.message.completed" {
						var msg struct {
							Role    string `json:"role"`
							Type    string `json:"type"`
							Content string `json:"content"`
						}
						if err := json.Unmarshal([]byte(dataStr), &msg); err != nil {
							continue
						}
						// 只要是 assistant 角色、内容不为空，就推送给前端
						if msg.Role == "assistant" && msg.Content != "" {
							if err := handler(msg.Content); err != nil {
								return err
							}
						}
					}
				}
			}
		}

		if err != nil {
			if err == io.EOF {
				return nil
			}
			return fmt.Errorf("读取流式响应失败: %w", err)
		}
	}
}

// GetConversation 获取历史对话记录
func (c *CozeClient) GetConversation(conversationId string) ([]CozeMessage, error) {
	url := fmt.Sprintf("%s/v1/conversation/%s/message", c.baseUrl, conversationId)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data []struct {
			Role        string `json:"role"`
			Content     string `json:"content"`
			ContentType string `json:"content_type"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	if result.Code != 0 {
		return nil, fmt.Errorf("Coze API 错误: %s", result.Msg)
	}

	messages := make([]CozeMessage, len(result.Data))
	for i, m := range result.Data {
		messages[i] = CozeMessage{
			Role:        m.Role,
			Content:     m.Content,
			ContentType: m.ContentType,
		}
	}

	return messages, nil
}
