package middleware

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"taxi25k/common/pkg"
)

func MiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("token")
		if token == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"data": nil,
				"msg":  "token不能为空",
			})
			return
			c.Abort()
		}
		gettoken, err := pkg.GetToken(token)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"data": nil,
				"msg":  "token解析失败",
			})
			return
			c.Abort()
		}
		c.Set("userId", gettoken["userId"])
		c.Next()
	}
}

func GetHeaderId(c *gin.Context) int {
	userId := c.GetHeader("userId")
	uid, _ := strconv.Atoi(userId)
	fmt.Println("当前登录的uid:", uid)
	return uid
}
