package request

// CozeChatRequest Coze AI 对话请求
// 类型：前台交互接口（Coze技能）
// 功能：向Coze Bot发送消息并获取AI回复
// 前端调用：application/json 方式提交
type CozeChatRequest struct {
	UserId  string `json:"user_id" binding:"required"` // 用户标识（必填）
	Message string `json:"message" binding:"required"` // 用户消息内容（必填）
	Stream  bool   `json:"stream"`                     // 是否流式返回（默认false）
}

// CozeHistoryRequest 获取Coze历史对话记录请求
type CozeHistoryRequest struct {
	ConversationId string `json:"conversation_id" binding:"required"` // 会话ID（必填）
}
