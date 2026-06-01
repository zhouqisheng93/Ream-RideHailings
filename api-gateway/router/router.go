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
		auth.POST("/update/location", api.DriverUpdateLocation)      //司机更新位置
		auth.POST("/order/passenger/add", api.OrderPassengerAdd)     //乘客下单
		auth.POST("/order/estimate/price", api.EstimatePrice)        // 预估价格
		auth.POST("/order/create/add", api.CreateOrder)              // 创建订单
		auth.POST("/order/get/ongoing/orders", api.GetOngoingOrders) // 获取进行中订单
		auth.POST("/order/cancel", api.CancelOrder)                  // 取消订单
		auth.POST("/order/get/detail", api.GetOrderDetail)           // 获取订单详情
		//auth.POST("/order/get/history", api.GetHistoryOrders)        // 获取历史订单
		//auth.POST("/order/initiate/payment", api.InitiatePayment)    // 发起支付
		auth.POST("/user/weather", api.Weather)                    //天气预报
		auth.POST("/user/seckill", api.Seckill)                    //秒杀
		auth.POST("/order/TripPublish", api.TripPublish)           //行程发布
		auth.POST("/user/baidu/face", api.BaiDuFace)               //百度人脸识别
		auth.POST("/user/realname/register", api.RealNameRegister) //用户实名注册
		// 证件管理
		auth.POST("/driver/document/upload", api.DriverUploadDocument) // 司机上传证件文件
		auth.POST("/driver/document/list", api.DriverGetDocuments)     // 查询司机证件
		auth.POST("/driver/document/audit", api.DriverAuditDocument)   // 审核司机证件
		// 安全交互
		auth.POST("/user/safety/emergency", api.EmergencyContact) // 紧急救援（联系客服/报警）
		auth.POST("/user/safety/share/trip", api.TripShare)       // 行程分享
		// 车辆备案
		auth.POST("/driver/car/register", api.CarRegister) // 车辆信息备案
		// 评价反馈
		auth.POST("/order/comment/create", api.CreateComment) // 创建评价
		auth.POST("/order/comment/list", api.GetComments)     // 查询评价
	}

}
