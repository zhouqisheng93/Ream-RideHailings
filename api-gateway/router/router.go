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
		auth.POST("/order/create/add", api.CreateOrder)              // 创建订单9
		auth.POST("/order/get/ongoing/orders", api.GetOngoingOrders) // 获取进行中订单
		auth.POST("/order/cancel", api.CancelOrder)                  // 取消订单
		auth.POST("/order/get/detail", api.GetOrderDetail)           // 获取订单详情
		auth.POST("/order/get/history", api.GetHistoryOrders)        // 分页获取历史订单
<<<<<<< HEAD
		//auth.POST("/order/initiate/payment", api.InitiatePayment)    // 发起支付
<<<<<<< HEAD

<<<<<<< HEAD
		auth.POST("/user/weather", api.Weather)          //天气预报
		auth.POST("/user/seckill", api.Seckill)          //秒杀
		auth.POST("/order/TripPublish", api.TripPublish) //行程发布
		auth.POST("/user/baidu/face", api.BaiDuFace)     //百度人脸识别

		auth.POST("/user/weather", api.Weather)                    //天气预报
		auth.POST("/user/rain_adaption", api.RainAdaption)        //AI雨天出行推荐
		auth.POST("/user/report_flooding", api.ReportFlooding)    //道路积水上报
=======

		auth.POST("/user/weather", api.Weather) //天气预报

>>>>>>> dev_yao
		auth.POST("/user/baidu/face", api.BaiDuFace)               //百度人脸识别
=======
		auth.POST("/order/TripPublish", api.TripPublish) //行程发布
		auth.POST("/user/baidu/face", api.BaiDuFace)     //百度人脸识别

		auth.POST("/user/weather", api.Weather) //天气预报

>>>>>>> dev_zx
		auth.POST("/user/realname/register", api.RealNameRegister) //用户实名注册
		auth.POST("/driver/list", api.DriverList)                  // 分页查询司机列表
		auth.POST("/driver/document/list", api.DriverGetDocuments) // 查询司机证件

=======
		auth.POST("/user/weather", api.Weather)                      //天气预报
		auth.POST("/user/baidu/face", api.BaiDuFace)                 //百度人脸识别
		auth.POST("/user/realname/register", api.RealNameRegister)   //用户实名注册
		auth.POST("/driver/list", api.DriverList)                    // 分页查询司机列表
		auth.POST("/driver/add", api.DriverAdd)                      // 司机注册
		auth.POST("/driver/document/list", api.DriverGetDocuments)   // 查询司机证件
		auth.POST("/driver/car/register", api.CarRegister)           // 车辆信息备案（临时放开权限）
		auth.POST("/order/TripPublish", api.TripPublish)             //行程发布
>>>>>>> dev_yxy
		// 安全交互
		auth.POST("/user/safety/emergency", api.EmergencyContact) // 紧急救援（联系客服/报警）
		auth.POST("/user/safety/share/trip", api.TripShare)       // 行程分享
		auth.POST("/user/hierarchy", api.UserHierarchy)            // 人员层级查询（上两级+下两级）
		// 评价反馈
		auth.POST("/order/comment/create", api.CreateComment) // 创建评价
		auth.POST("/order/comment/list", api.GetComments)     // 查询评价

		// Coze AI 智能对话
		auth.POST("/user/coze/chat", api.CozeChat)       // Coze Bot对话
		auth.POST("/user/coze/history", api.CozeHistory) // Coze历史对话

		// 司机位置追踪
		auth.POST("/api/v1/tracking/report", api.ReportLocation)                   // 司机位置上报（POST）
		auth.GET("/api/v1/tracking/location", api.GetLatestLocation)               // 查询司机最新位置（GET）
		auth.GET("/api/v1/tracking/track", api.GetTrack)                           // 查询司机历史轨迹（GET）
		auth.POST("/user/rain_adaption", api.RainAdaption)                         //AI雨天出行推荐
		auth.POST("/user/report_flooding", api.ReportFlooding)                     //道路积水上报
		auth.POST("/user/push_traffic_notification", api.PushTrafficNotification)  //动态路线/交通提醒
		auth.POST("/user/rain_shelter_pickup", api.RainShelterPickup)              //避雨上车点导航
		auth.POST("/driver/route/notification", api.UpdateDriverRouteNotification) // 司机路线变更通知（避让积水/事故）
		auth.POST("/driver/emergency/verify", api.VerifyEmergencyStandards)        // 极端天气紧急标准验证（四驱/驾龄/物资）
		// 订单组合搜索（GET方法，支持Query参数）
		auth.GET("/api/v1/orders", api.SearchOrders) // 订单组合搜索
		auth.GET("/api/v1/orders/stats", api.GetOrderStats) // 订单聚合统计（各状态分布+来源+今日数据）
		// 取消订单V2（PUT方法，支持幂等键+取消原因+审计）
		auth.PUT("/api/v1/orders/:order_id/cancel", api.CancelOrderV2) // 取消订单V2
		// 订单改派（POST方法，触发重新派单）
		auth.POST("/api/v1/orders/:order_id/re-dispatch", api.ReDispatchOrder) // 订单改派
		// 合规状态查询（所有人可查询自己）
		auth.POST("/driver/compliance/status", api.ComplianceStatus) // 查询合规状态
		auth.POST("/driver/document/audit", api.DriverAuditDocument) // 审核司机证件（临时放开权限）
		auth.POST("/route/create", api.CreateFixedRoute)             // 创建固定路线（临时放开权限）
		auth.GET("/route/list", api.ListFixedRoutes)                 // 查询所有固定路线（临时放开权限）
		auth.GET("/route/detail/:route_id", api.GetRouteDetail)      // 根据ID查询路线详情（临时放开权限）
		auth.POST("/route/assign", api.AssignRouteToOrder)           // 为订单分配路线（临时放开权限）

		// ── 人员管理（乘客/司机） ──
		auth.POST("/personnel/detail", api.GetPersonnelDetail)        // 人员详情查询
		auth.POST("/user/profile/update", api.UpdatePassengerProfile) // 乘客资料更新
		auth.POST("/driver/auth/submit", api.SubmitDriverAuth)        // 司机资质提交
		auth.PATCH("/driver/status/update", api.UpdateDriverStatus)   // 司机状态变更

		// ── 仅管理员 (RoleAdmin) ──
		admin := r.Group("/auth").Use(middleware.MiddleWare(), middleware.PermissionMiddleware(consts.RoleAdmin))
		{
<<<<<<< HEAD
			admin.POST("/driver/document/audit", api.DriverAuditDocument) // 审核司机证件
			admin.POST("/driver/compliance/audit", api.ComplianceAudit)   // 统一合规审核
			admin.POST("/driver/remind/trigger", api.TriggerRemind)       // 手动触发到期提醒
			admin.POST("/user/seckill", api.Seckill)                      // 秒杀管理
=======
			admin.POST("/driver/compliance/audit", api.ComplianceAudit) // 统一合规审核
			admin.POST("/driver/remind/trigger", api.TriggerRemind)     // 手动触发到期提醒
			admin.POST("/user/seckill", api.Seckill)                    // 秒杀管理
			// 固定路线管理
			admin.POST("/route/update", api.UpdateFixedRoute)        // 更新固定路线
			admin.POST("/route/delete", api.DeleteFixedRoute)        // 删除固定路线
			// 班次任务管理
			admin.POST("/shift/task/create", api.CreateShiftTask) // 创建班次任务（为司机分配路线）
>>>>>>> dev_yxy
		}

		// ── 仅司机 (RoleDriver) ──
		driver := r.Group("/auth").Use(middleware.MiddleWare(), middleware.PermissionMiddleware(consts.RoleDriver))
		{
			driver.POST("/update/location", api.DriverUpdateLocation)        // 司机更新位置
			driver.POST("/driver/document/upload", api.DriverUploadDocument) // 司机上传证件文件
<<<<<<< HEAD
			driver.POST("/driver/car/register", api.CarRegister)             // 车辆信息备案
			// ── 司机端核心功能（新增） ──

=======
			driver.GET("/route/current", api.GetDriverCurrentRoute)          // 查询当前分配的路线
			driver.POST("/route/report", api.ReportRouteProgress)            // 上报路线行驶进度
			// 班次任务
			driver.GET("/shift/tasks", api.ListDriverShiftTasks)            // 查看我的班次任务列表
			driver.GET("/shift/task/:task_id", api.GetShiftTaskDetail)      // 查看班次任务详情（含站点导航）
			driver.POST("/shift/task/:task_id/start", api.StartShiftTask)   // 开始执行班次任务（生成站点导航）
			driver.POST("/shift/task/:task_id/checkin", api.CheckInStation) // 站点签到（上报实际到达时间）
>>>>>>> dev_yxy
		}

		// ── 仅乘客 (RolePassenger) ──
		passenger := r.Group("/auth").Use(middleware.MiddleWare(), middleware.PermissionMiddleware(consts.RolePassenger))
		{
			passenger.POST("/order/passenger/add", api.OrderPassengerAdd) // 乘客下单
<<<<<<< HEAD
=======
			passenger.GET("/route/order/:order_id", api.GetOrderRoute)    // 查看订单固定路线
			// 线路搜索与详情：乘客可按名称/起点/终点搜索可用线路，点击查看完整路径和站点ETA
			passenger.GET("/route-line/search", api.SearchRouteLines)             // GET ?keyword=&page=1&page_size=10 搜索可用线路
			passenger.GET("/route-line/detail/:route_id", api.GetRouteLineDetail) // GET /:route_id 查看线路详情（含行驶路径/沿途站点/预计到达时间）
>>>>>>> dev_yxy
		}

	}
	r.POST("/notify", api.Notify) //支付宝回调

}
