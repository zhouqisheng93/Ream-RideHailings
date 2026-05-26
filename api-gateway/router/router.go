package router

import (
	"net/http"
	"taxi25k/api-gateway/handler/api"
	"taxi25k/common/middleware"

	"github.com/gin-gonic/gin"
)

func Router(r *gin.Engine) {
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "hello World!")
	})
	r.POST("/sms", api.Sms)           //短信验证码
	r.POST("/register", api.Register) //用户注册
	r.POST("/login", api.Login)       //用户登录
	auth := r.Group("/auth").Use(middleware.MiddleWare())
	{
		auth.POST("/user/UserUp", api.UserUp)         //用户内容更新
		auth.POST("/user/UserSearch", api.UserSearch) //用户列表
		auth.POST("/driver/DriverAdd", api.DriverAdd) //司机注册
		auth.POST("/driver/audit", api.DriverAudit)   //司机审核
		auth.GET("/list", api.DriverList)
		auth.POST("/update/location", api.DriverUpdateLocation)
		auth.POST("/order/passenger/add", api.OrderPassengerAdd) //乘客下单
		auth.POST("/user/weather", api.Weather)                  //天气预报
		auth.POST("/user/seckill", api.Seckill)                  //秒杀
		auth.POST("/order/TripPublish", api.TripPublish)         //行程发布
	}

}
