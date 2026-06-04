package pkg

import (
	"log"
	"strings"

	"github.com/gin-gonic/gin"
)

// 错误返回值
func FailResponse(c *gin.Context, msg string) {
	c.JSON(200, gin.H{
		"code": 500,
		"msg":  msg,
		"data": nil,
	})
}

// 正确返回值
func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "success",
		"data": data,
	})
}

// MaskPhone 手机号脱敏：138****1234
// 小于7位的手机号只显示前1后1，其余打星号
func MaskPhone(phone string) string {
	if phone == "" {
		return ""
	}
	n := len([]rune(phone))
	if n < 3 {
		return strings.Repeat("*", n)
	}
	if n <= 7 {
		return string([]rune(phone)[:1]) + strings.Repeat("*", n-2) + string([]rune(phone)[n-1:])
	}
	return phone[:3] + "****" + phone[7:]
}

// MaskRealName 真实姓名脱敏：张** 或 三**李
func MaskRealName(name string) string {
	if name == "" {
		return ""
	}
	runes := []rune(name)
	if len(runes) == 1 {
		return "*"
	}
	if len(runes) == 2 {
		return string(runes[0]) + "*"
	}
	// >=3个字：保留首尾，中间全星号
	stars := strings.Repeat("*", len(runes)-2)
	return string(runes[0]) + stars + string(runes[len(runes)-1])
}

// MaskIdCard 身份证号脱敏：3201**********1234
func MaskIdCard(idCard string) string {
	if len(idCard) < 8 {
		return strings.Repeat("*", len(idCard))
	}
	return idCard[:4] + strings.Repeat("*", 12) + idCard[len(idCard)-4:]
}

// VerifyAndLog 校验结果并记录日志
func VerifyAndLog(c *gin.Context, err error, msg string) {
	if err != nil {
		log.Printf("[%s] 失败: %v", msg, err)
	}
}

// tabbitmq秒杀结构体
type RabbitMqShop struct {
	OrderNum string `json:"orderNum"`
	ShopId   string `json:"shopId"`
	Uid      int    `json:"uid"`
	Times    int    `json:"times"`
	Status   string `json:"status"`
}
