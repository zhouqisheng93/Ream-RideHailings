package router

import (
	"taxi25k/api-gateway/handler/api"
	"taxi25k/common/middleware"

	"github.com/gin-gonic/gin"
)

func Router(r *gin.Engine) {
	r.POST("/sms", api.Sms)                        //短信验证码
	r.POST("/register", api.Register)              //用户注册
	r.POST("/login", api.Login)                    //用户登录
	r.POST("/coupon", api.CouponAdd)               //优惠卷添加
	r.POST("/coupon/issue", api.CouponIssue)       //管理员发放优惠卷
	r.POST("/coupon/display", api.CouponDisplay)   //优惠卷展示
	r.POST("/coupon/validate", api.CouponValidate) //优惠券校验与试算
	auth := r.Group("/auth").Use(middleware.MiddleWare())
	{
		auth.POST("/update/location", api.DriverUpdateLocation)      //司机更新位置
		auth.POST("/order/passenger/add", api.OrderPassengerAdd)     //乘客下单
		auth.POST("/order/estimate/price", api.EstimatePrice)        // 预估价格
		auth.POST("/order/create/add", api.CreateOrder)              // 创建订单
		auth.POST("/order/get/ongoing/orders", api.GetOngoingOrders) // 获取进行中订单
		auth.POST("/order/cancel", api.CancelOrder)                  // 取消订单
		auth.POST("/order/get/detail", api.GetOrderDetail)           // 获取订单详情
		//auth.POST("/order/get/history", api.GetHistoryOrders)        // 获取历史订单
		//auth.POST("/order/initiate/payment", api.InitiatePayment)    // 发起支付
		auth.POST("/user/weather", api.Weather)          //天气预报
		auth.POST("/user/seckill", api.Seckill)          //秒杀
		auth.POST("/order/TripPublish", api.TripPublish) //行程发布
		auth.POST("/user/baidu/face", api.BaiDuFace)     //百度人脸识别
	}

}
