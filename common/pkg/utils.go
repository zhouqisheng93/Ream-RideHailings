package pkg

import "github.com/gin-gonic/gin"

func FailResponse(c *gin.Context, msg string) {
	c.JSON(200, gin.H{
		"code": 500,
		"msg":  msg,
		"data": nil,
	})
}

func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "success",
		"data": data,
	})
}

// tabbitmq秒杀结构体
type RabbitMqShop struct {
	OrderNum string `json:"orderNum"`
	ShopId   string `json:"shopId"`
	Uid      int    `json:"uid"`
	Times    int    `json:"times"`
	Status   string `json:"status"`
}
