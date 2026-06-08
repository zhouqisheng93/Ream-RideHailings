package router

import (
	"taxi25k/api-gateway/handler/api"
	"taxi25k/common/middleware"
	"taxi25k/common/pkg/consts"

	"github.com/gin-gonic/gin"
)

func Router(r *gin.Engine) {
	// ==================== WebSocket 实时追踪 ====================
	r.GET("/api/v1/ws/tracking", api.WsTracking) // WebSocket 建立长连接
	r.GET("/api/v1/ws/health", api.WsHealth)     // WebSocket 服务健康检查

	r.POST("/sms", api.Sms)                        //短信验证码
	r.POST("/register", api.Register)              //用户注册
	r.POST("/login", api.Login)                    //用户登录
	r.POST("/coupon", api.CouponAdd)               //优惠卷添加
	r.POST("/coupon/issue", api.CouponIssue)       //管理员发放优惠卷
	r.POST("/coupon/display", api.CouponDisplay)   //优惠卷展示
	r.POST("/coupon/validate", api.CouponValidate) //优惠券校验与试算
	auth := r.Group("/auth").Use(middleware.MiddleWare())
	{
		// 公共（乘客/司机均可访问）
		auth.POST("/order/estimate/price", api.EstimatePrice)        // 预估价格
		auth.POST("/order/create/add", api.CreateOrder)              // 创建订单
		auth.POST("/order/get/ongoing/orders", api.GetOngoingOrders) // 获取进行中订单
		auth.POST("/order/cancel", api.CancelOrder)                  // 取消订单
		auth.POST("/order/get/detail", api.GetOrderDetail)           // 获取订单详情
		auth.POST("/order/get/history", api.GetHistoryOrders)        // 分页获取历史订单
		//auth.POST("/order/initiate/payment", api.InitiatePayment)    // 发起支付
		auth.POST("/user/weather", api.Weather)                    //天气预报
		auth.POST("/user/baidu/face", api.BaiDuFace)               //百度人脸识别
		auth.POST("/user/realname/register", api.RealNameRegister) //用户实名注册
		auth.POST("/driver/list", api.DriverList)                  // 分页查询司机列表
		auth.POST("/driver/document/list", api.DriverGetDocuments) // 查询司机证件
		auth.POST("/order/TripPublish", api.TripPublish)           //行程发布
		// 安全交互
		auth.POST("/user/safety/emergency", api.EmergencyContact) // 紧急救援（联系客服/报警）
		auth.POST("/user/safety/share/trip", api.TripShare)       // 行程分享
		// 评价反馈
		auth.POST("/order/comment/create", api.CreateComment) // 创建评价
		auth.POST("/order/comment/list", api.GetComments)     // 查询评价
		auth.GET("/user/bill/check", api.BillCheck)           // 账单核对
		// 订单组合搜索（GET方法，支持Query参数）
		auth.GET("/api/v1/orders", api.SearchOrders) // 订单组合搜索
		// 取消订单V2（PUT方法，支持幂等键+取消原因+审计）
		auth.PUT("/api/v1/orders/:order_id/cancel", api.CancelOrderV2) // 取消订单V2
		// 订单改派（POST方法，触发重新派单）
		auth.POST("/api/v1/orders/:order_id/re-dispatch", api.ReDispatchOrder) // 订单改派
		// 用户订单历史记录（POST方法，支持按状态筛选，查看个人历史出行记录）
		auth.POST("/order/user/list", api.GetUserOrderList) // 用户订单历史记录
		// 购票预订（POST方法，用户在线预订货车/顺风车车票并生成支付链接）
		auth.POST("/order/purchase/ticket", api.PurchaseTicket) // 购票预订
		// 退票申请（POST方法，用户提交退票请求进入审核流程）
		auth.POST("/order/apply/refund", api.ApplyRefund) // 退票申请
		// 退款申请查询（GET方法，用户查询退款进度、金额、返还方式）
		auth.GET("/user/refund/status", api.RefundStatus) // 退款申请查询

		// 司机位置追踪
		auth.POST("/api/v1/tracking/report", api.ReportLocation)     // 司机位置上报（POST）
		auth.GET("/api/v1/tracking/location", api.GetLatestLocation) // 查询司机最新位置（GET）
		auth.GET("/api/v1/tracking/track", api.GetTrack)             // 查询司机历史轨迹（GET）

		// 合规状态查询（所有人可查询自己）
		auth.POST("/driver/compliance/status", api.ComplianceStatus) // 查询合规状态

		// ── 仅管理员 (RoleAdmin) ──
		admin := r.Group("/auth").Use(middleware.MiddleWare(), middleware.PermissionMiddleware(consts.RoleAdmin))
		{
			admin.POST("/driver/document/audit", api.DriverAuditDocument) // 审核司机证件
			admin.POST("/driver/compliance/audit", api.ComplianceAudit)   // 统一合规审核
			admin.POST("/driver/remind/trigger", api.TriggerRemind)       // 手动触发到期提醒
			admin.POST("/user/seckill", api.Seckill)                      // 秒杀管理
		}

		// ── 仅司机 (RoleDriver) ──
		driver := r.Group("/auth").Use(middleware.MiddleWare(), middleware.PermissionMiddleware(consts.RoleDriver))
		{
			driver.POST("/update/location", api.DriverUpdateLocation)        // 司机更新位置
			driver.POST("/driver/document/upload", api.DriverUploadDocument) // 司机上传证件文件
			driver.POST("/driver/car/register", api.CarRegister)             // 车辆信息备案
			driver.POST("/driver/dispute/report", api.DisputeReport)         // 账单差异反馈（争议上报）
			driver.GET("/driver/bill/list", api.DriverBillList)              // 司机收益发票查询
			driver.PUT("/order/trip/status", api.UpdateTripStatus)           // 行程状态更新（司机上报行程阶段）
		}

		// ── 仅乘客 (RolePassenger) ──
		passenger := r.Group("/auth").Use(middleware.MiddleWare(), middleware.PermissionMiddleware(consts.RolePassenger))
		{
			passenger.POST("/order/passenger/add", api.OrderPassengerAdd) // 乘客下单
		}
	}
	r.POST("/notify", api.Notify) //支付宝回调

}
