package api

import (
	"context"
	"encoding/base64"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/goccy/go-json"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"taxi25k/RabbitMQ"
	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/models"
	"taxi25k/common/pkg"
	"taxi25k/common/pkg/consts"
	"taxi25k/common/recommend"
	pbu "taxi25k/common/proto/user"
	"time"
)

func Sms(c *gin.Context) {
	var form request.SmsRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.UserClient.Sms(c, &pbu.SmsReq{Phone: form.Phone})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

func Register(c *gin.Context) {
	var form request.RegisterRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.UserClient.Register(c, &pbu.RegisterReq{
		Phone:    form.Phone,
		Password: form.Phone,
		Code:     form.Phone,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}
func Login(c *gin.Context) {
	var form request.LoginRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.UserClient.Login(c, &pbu.LoginReq{
		Phone:    form.Phone,
		Password: form.Password,
		Code:     form.Code,
		Type:     int64(form.Type),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}

	// 查询用户角色，注入 JWT
	role := consts.RolePassenger
	var user models.User
	if err := config.DB.First(&user, r.Id).Error; err == nil {
		role = user.Role
	}

	token, _ := pkg.TokenHandler(strconv.FormatInt(r.Id, 10), role)
	pkg.SuccessResponse(c, gin.H{
		"token": token,
		"user": gin.H{
			"id":       r.Id,
			"role":     role,
			"roleName": consts.RoleName[role],
		},
	})
}

func UserUp(c *gin.Context) {
	var form request.UpUserRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.UserClient.UserUp(c, &pbu.UserUpReq{
		Id:       int64(form.Id),
		NickName: form.NickName,
		Avatar:   form.Avatar,
		IdCard:   form.IdCard,
		IsName:   form.IsName,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

func UserSearch(c *gin.Context) {
	r, err := config.UserClient.UserSearch(c, &pbu.UserSearchReq{})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

func RealNameRegister(c *gin.Context) {
	var form request.RealNameRegisterRequest
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.UserClient.RealNameRegister(c, &pbu.RealNameRegisterReq{
		UserId: int64(form.UserId),
		IsName: form.IsName,
		IdCard: form.IdCard,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	if r.Success {
		pkg.SuccessResponse(c, r)
	} else {
		pkg.FailResponse(c, r.Message)
	}
}

func Weather(c *gin.Context) {
	var form request.WeatherRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数缺失"})
		return
	}
	str1 := pkg.GetSetTianqi(form.City)
	list := pkg.Tianqi(str1)
	pkg.SuccessResponse(c, list)
}

func Seckill(c *gin.Context) {
	key := "yanjin"
	var form request.SeckillRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数缺失"})
		return
	}
	num, err := config.RDB.LPop(config.Ctx, key).Result()
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	nums := pkg.Snow()
	RShop := pkg.RabbitMqShop{
		OrderNum: strconv.FormatInt(nums, 10),
		ShopId:   strconv.Itoa(form.Gid),
		Uid:      form.Uid,
		Times:    int(time.Now().Add(time.Minute * 1).Unix()),
		Status:   "未支付",
	}
	jsonData, _ := json.Marshal(RShop)
	rabbitmq := RabbitMQ.NewRabbitMQSimple(RabbitMQ.ADDORDER)
	rabbitmq.PublishSimple(string(jsonData))
	fmt.Println("发送成功！")
	pkg.SuccessResponse(c, num)
}

func BaiDuFace(c *gin.Context) {
	// 1. 读取配置（和原来保持一致）
	data := config.ConfigData.BaiDuFace
	configDate := pkg.Config{
		ApiKey:    data.ApiKey,
		SecretKey: data.SecretKey,
		GroupID:   data.GroupId,
		AppId:     data.AppId,
		BaseURL:   data.BaseUrl, // 确保你配置里有 BaseURL
	}
	client := pkg.NewBaiduFaceClient(configDate)

	// 2. 从 HTTP 请求中读取上传的文件（关键改动）
	file, err := c.FormFile("image") // 前端上传的字段名是 "image"
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "msg": "获取上传文件失败: " + err.Error()})
		return
	}

	// 3. 基础校验：文件大小（和你 pkg 里的 2MB 限制保持一致）
	if file.Size > 2*1024*1024 {
		c.JSON(400, gin.H{"code": 400, "msg": "图片大小不能超过2MB"})
		return
	}

	// 4. 打开文件并读取内容
	src, err := file.Open()
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": "打开上传文件失败: " + err.Error()})
		return
	}
	defer src.Close()

	// 5. 读取文件内容并转 Base64（兼容你现有的 pkg 逻辑）
	fileBytes, err := io.ReadAll(src)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": "读取文件内容失败: " + err.Error()})
		return
	}
	imgBase64 := base64.StdEncoding.EncodeToString(fileBytes)

	// 6. 调用百度人脸添加接口（和原来保持一致）
	if err := client.BaiDuFaceAdd(imgBase64); err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": "人脸添加失败: " + err.Error()})
		return
	}

	// 7. 成功响应（可以把 face_token 返回给前端）
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "人脸添加成功",
	})
}

// EmergencyContact 紧急救援
func EmergencyContact(c *gin.Context) {
	var form request.EmergencyContactRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.UserClient.EmergencyContact(c, &pbu.EmergencyContactReq{
		UserId:        int64(form.UserId),
		OrderNo:       form.OrderNo,
		EmergencyType: int32(form.EmergencyType),
		Latitude:      form.Latitude,
		Longitude:     form.Longitude,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	if r.Success {
		pkg.SuccessResponse(c, r)
	} else {
		pkg.FailResponse(c, r.Message)
	}
}

// RainAdaption AI出行推荐策略接口（rain_adaption）
// @summary   雨天出行AI推荐
// @description  向用户反馈避雨点建议、费用上浮区间及预计等待时间
// @tags     前台交互接口（Coze技能）
// @accept    application/json
// @produce   application/json
// @param     city      查询参数 城市名称（必填），如"深圳市"
// @param     longitude 查询参数 用户当前经度（可选）
// @param     latitude  查询参数 用户当前纬度（可选）
// @success   200 {object} pkg.RainAdaptionResp "AI推荐数据"
// @router    /auth/user/rain_adaption [post]
func RainAdaption(c *gin.Context) {
	// 1. 绑定请求参数
	var form request.RainAdaptionRequest
	if err := c.ShouldBind(&form); err != nil {
		// 参数绑定失败：返回参数缺失提示
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 2. 城市名称兜底校验
	if form.City == "" {
		pkg.FailResponse(c, "城市名称(city)不能为空")
		return
	}

	// 3. 调用核心推荐引擎生成雨天出行建议
	resp := pkg.RainAdaption(form.City, form.Longitude, form.Latitude)

	// 4. 返回成功响应
	pkg.SuccessResponse(c, resp)
}

// ReportFlooding 道路积水上报接口（report_flooding）
// @summary   道路积水上报
// @description  接收用户上传的照片和坐标，实时触发系统风险评估
// @tags     前台数据采集接口
// @accept    multipart/form-data
// @produce   application/json
// @param     file        表单字段  积水现场照片（必填，支持jpg/png）
// @param     user_id     表单字段  用户ID（必填）
// @param     longitude   表单字段  积水点经度（必填，GCJ-02坐标系）
// @param     latitude    表单字段  积水点纬度（必填）
// @param     city        表单字段  城市名称（必填，如"深圳市"）
// @param     description 表单字段  备注描述（可选，如"水深约20cm"）
// @success   200 {object} pkg.FloodReportResponse "风险评估结果"
// @router    /auth/user/report_flooding [post]
func ReportFlooding(c *gin.Context) {
	// ==================== Step 1: 获取上传文件 ====================
	file, err := c.FormFile("file")
	if err != nil {
		pkg.FailResponse(c, "请选择要上传的积水现场照片")
		return
	}

	// ==================== Step 2: 获取表单参数 ====================
	userIdStr := c.PostForm("user_id")
	longitudeStr := c.PostForm("longitude")
	latitudeStr := c.PostForm("latitude")
	city := c.PostForm("city")
	description := c.PostForm("description")

	// 必填参数校验
	if userIdStr == "" || longitudeStr == "" || latitudeStr == "" || city == "" {
		pkg.FailResponse(c, "参数缺失: user_id、longitude、latitude、city 为必填项")
		return
	}

	// userId 转换
	userId, err := strconv.ParseInt(userIdStr, 10, 64)
	if err != nil || userId <= 0 {
		pkg.FailResponse(c, "user_id 格式错误，必须为正整数")
		return
	}

	// 经纬度转换
	longitude, err := strconv.ParseFloat(longitudeStr, 64)
	if err != nil || longitude < -180 || longitude > 180 {
		pkg.FailResponse(c, "longitude 格式错误，合法范围: -180 ~ 180")
		return
	}
	latitude, err := strconv.ParseFloat(latitudeStr, 64)
	if err != nil || latitude < -90 || latitude > 90 {
		pkg.FailResponse(c, "latitude 格式错误，合法范围: -90 ~ 90")
		return
	}

	// ==================== Step 3: 校验文件大小（最大10MB） ====================
	const maxFileSize = 10 * 1024 * 1024 // 10MB
	if file.Size > maxFileSize {
		pkg.FailResponse(c, fmt.Sprintf("文件大小不能超过%dMB", maxFileSize/(1024*1024)))
		return
	}

	// ==================== Step 4: 校验文件扩展名（安全校验） ====================
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".bmp": true, ".webp": true}
	if !allowedExts[ext] {
		pkg.FailResponse(c, "不支持的文件格式，仅支持 jpg/jpeg/png/bmp/webp")
		return
	}

	// ==================== Step 5: 上传文件到七牛云存储 ====================
	// 路径格式: flood_reports/{user_id}/{timestamp}{ext}
	key := fmt.Sprintf("flood_reports/%d/%d%s", userId, time.Now().UnixMilli(), ext)

	uploader := pkg.NewQiniuUploader()
	fileURL, err := uploader.UploadFile(file, key)
	if err != nil {
		pkg.FailResponse(c, "文件上传到云存储失败: "+err.Error())
		return
	}

	// ==================== Step 6: 调用积水微服务 gRPC ====================
	// 通过 gRPC → flooding_srv 进行风险评估
	floodClient := getFloodClient()
	rpcResp, err := floodClient.ReportFlooding(c, &pkg.FloodReportRequest{
		UserId:      userId,
		FileURL:     fileURL,
		FileName:    file.Filename,
		FileSize:    file.Size,
		Longitude:   longitude,
		Latitude:    latitude,
		Description: description,
		City:        city,
	})
	if err != nil {
		// gRPC 调用失败时返回降级提示（文件已上传成功，但评估未完成）
		pkg.FailResponse(c, "风险评估服务暂时不可用，您的照片已保存: "+err.Error())
		return
	}

	// 服务端返回业务错误
	if rpcResp.Code != 200 {
		pkg.FailResponse(c, rpcResp.Msg)
		return
	}

	// ==================== Step 7: 返回成功响应（含风险评估结果） ====================
	pkg.SuccessResponse(c, gin.H{
		"report_id":        rpcResp.ReportId,
		"file_url":         fileURL,
		"risk_level":       rpcResp.RiskLevel,
		"risk_description": rpcResp.RiskDescription,
		"safety_tips":      rpcResp.SafetyTips,
		"alert_triggered":  rpcResp.AlertTriggered,
		"alert_message":    rpcResp.AlertMessage,
	})

	// 日志记录：用于运维审计
	log.Printf("[积水上报] userId=%d city=%s lng=%f lat=%f risk=%s reportId=%d", userId, city, longitude, latitude, rpcResp.RiskLevel, rpcResp.ReportId)
}

// getFloodClient 创建积水服务 gRPC 客户端
// 复用 driver-srv 的 gRPC 连接（积水服务注册在 driver-srv 上）
func getFloodClient() pkg.FloodClient {
	return pkg.NewFloodClient(config.FloodConn)
}

// PushTrafficNotification 动态路线/交通提醒接口（push_traffic_notification）
// @summary   动态路线/交通提醒
// @description  在行程中实时预警事故或变道建议，刷新"动态路线面板"，支持"切换路线"/"锁定选择"
// @tags     前台展示接口
// @accept    application/json
// @produce   application/json
// @param     body  body  request.PushTrafficNotificationRequest  true  "交通提醒请求体"
// @success   200   {object} pkg.PushTrafficNotificationResp "动态路线面板数据"
// @router    /auth/user/push_traffic_notification [post]
func PushTrafficNotification(c *gin.Context) {
	var form request.PushTrafficNotificationRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// ==================== Step 1: 调用交通提醒微服务 gRPC ====================
	trafficClient := pkg.NewTrafficClient(config.TrafficConn)
	rpcResp, err := trafficClient.PushTrafficNotification(c, &pkg.PushTrafficNotificationReq{
		UserId:    form.UserId,
		OrderId:   form.OrderId,
		DriverId:  form.DriverId,
		Longitude: form.Longitude,
		Latitude:  form.Latitude,
		City:      form.City,
		Action:    form.Action,
		RouteId:   form.RouteId,
	})
	if err != nil {
		pkg.FailResponse(c, "交通提醒服务暂时不可用: "+err.Error())
		return
	}

	// 服务端返回业务错误
	if rpcResp.Code != 200 {
		pkg.FailResponse(c, rpcResp.Msg)
		return
	}

	// ==================== Step 2: 返回动态路线面板完整数据 ====================
	pkg.SuccessResponse(c, gin.H{
		"notifications":    rpcResp.Notifications,
		"routes":           rpcResp.Routes,
		"current_route_id": rpcResp.CurrentRouteId,
		"route_locked":     rpcResp.RouteLocked,
		"server_time":      rpcResp.ServerTime,
		"action_result":    rpcResp.ActionResult,
	})

	// 日志记录
	log.Printf("[交通提醒] userId=%d orderId=%d action=%s city=%s notifications=%d routes=%d",
		form.UserId, form.OrderId, form.Action, form.City, len(rpcResp.Notifications), len(rpcResp.Routes))
}

// RainShelterPickup 避雨上车点导航接口（rain_shelter_pickup）
// @summary   避雨上车点推荐
// @description  引导用户前往带雨棚的推荐位置，展示步行距离、空车数量及专属优惠券
// @tags     前台功能接口
// @accept    application/json
// @produce   application/json
// @param     body  body  request.RainShelterPickupRequest  true  "避雨上车点查询请求"
// @success   200   {object} pkg.RainShelterPickupResp "推荐上车点列表"
// @router    /auth/user/rain_shelter_pickup [post]
func RainShelterPickup(c *gin.Context) {
	// ==================== Step 1: 绑定请求参数 ====================
	var form request.RainShelterPickupRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// ==================== Step 2: 调用避雨上车点微服务 gRPC ====================
	shelterClient := pkg.NewRainShelterClient(config.RainShelterConn)
	rpcResp, err := shelterClient.GetPickupPoints(c, &pkg.RainShelterPickupReq{
		UserId:    form.UserId,
		Longitude: form.Longitude,
		Latitude:  form.Latitude,
		City:      form.City,
	})
	if err != nil {
		pkg.FailResponse(c, "避雨上车点服务暂时不可用: "+err.Error())
		return
	}

	// 服务端返回业务错误
	if rpcResp.Code != 200 {
		pkg.FailResponse(c, rpcResp.Msg)
		return
	}

	// ==================== Step 3: 返回推荐上车点列表 ====================
	pkg.SuccessResponse(c, gin.H{
		"pickup_points": rpcResp.PickupPoints,
		"city":          rpcResp.City,
		"total_cars":    rpcResp.TotalCars,
		"weather_tip":   rpcResp.WeatherTip,
		"server_time":   rpcResp.ServerTime,
	})

	// 日志记录
	log.Printf("[避雨上车点] userId=%d city=%s lng=%f lat=%f 推荐点数=%d 总空车=%d",
		form.UserId, form.City, form.Longitude, form.Latitude,
		len(rpcResp.PickupPoints), rpcResp.TotalCars)
}

// CozeChat Coze AI 智能对话接口
// @summary   Coze AI对话
// @description  向Coze Bot提问并获取AI回复，支持多轮对话历史自动保存
// @tags     前台交互接口（Coze技能）
// @accept    application/json
// @produce   text/event-stream,application/json
// @param     body  body  request.CozeChatRequest  true  "对话请求体"
// @success   200   {object} pkg.CozeChatRespUnified "AI回复"
// @router    /auth/user/coze/chat [post]
func CozeChat(c *gin.Context) {
	var form request.CozeChatRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	if form.Message == "" {
		pkg.FailResponse(c, "消息内容不能为空")
		return
	}

	cfg := config.ConfigData.Coze
	client := pkg.NewCozeClientWithConfig(cfg.ApiKey, cfg.BotId, cfg.BaseUrl)

	if form.Stream {
		// 关键：设置完整的SSE响应头
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Status(http.StatusOK)

		// 关键：延长Gin上下文超时，避免请求被提前断开
		ctx, cancel := context.WithTimeout(c.Request.Context(), 300*time.Second)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)

		// 调用ChatStream，把内容推给前端
		err := client.ChatStream(form.UserId, form.Message, func(chunk string) error {
			// 严格按SSE格式写入：data: 内容\n\n
			_, writeErr := c.Writer.Write([]byte("data: " + chunk + "\n\n"))
			if writeErr != nil {
				return writeErr
			}
			// 强制刷新缓冲区，ApiPost才能实时收到数据
			c.Writer.Flush()
			return nil
		})

		if err != nil {
			c.Writer.Write([]byte("data: [ERROR] " + err.Error() + "\n\n"))
			c.Writer.Flush()
		}
		// 流结束后发送结束标记
		c.Writer.Write([]byte("data: [DONE]\n\n"))
		c.Writer.Flush()
		return
	}

	// 非流式模式
	resp, err := client.Chat(form.UserId, form.Message)
	if err != nil {
		pkg.FailResponse(c, "Coze AI服务暂时不可用: "+err.Error())
		return
	}

	pkg.SuccessResponse(c, resp)
	log.Printf("[Coze对话] userid=%s chatId=%s convId=%s tokens=%d",
		form.UserId, resp.ChatId, resp.ConversationId, resp.TokenCount)
}

// CozeHistory 获取Coze历史对话记录
// @summary   获取Coze历史对话
// @description  根据会话ID查询历史对话消息列表
// @tags     前台交互接口（Coze技能）
// @accept    application/json
// @produce   application/json
// @param     body  body  request.CozeHistoryRequest  true  "历史记录请求体"
// @success   200   {array}  pkg.CozeMessage "历史消息列表"
// @router    /auth/user/coze/history [post]
func CozeHistory(c *gin.Context) {
	var form request.CozeHistoryRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	client := pkg.NewCozeClient()
	messages, err := client.GetConversation(form.ConversationId)
	if err != nil {
		pkg.FailResponse(c, "获取历史记录失败: "+err.Error())
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"conversation_id": form.ConversationId,
		"messages":        messages,
	})
	log.Printf("[Coze历史] conversationId=%s 消息数=%d", form.ConversationId, len(messages))
}

// TripShare 行程分享
func TripShare(c *gin.Context) {
	var form request.TripShareRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.UserClient.TripShare(c, &pbu.TripShareReq{
		UserId:  int64(form.UserId),
		OrderNo: form.OrderNo,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	if r.Success {
		pkg.SuccessResponse(c, r)
	} else {
		pkg.FailResponse(c, r.Message)
	}
}

// UserHierarchy 人员层级查询接口
// @summary   人员上下级关系查询
// @description  根据人员ID查询上三级（父级、祖父级、曾祖父级）和下三级（子级、孙级、曾孙级）
// @tags     后台管理接口
// @accept    application/json
// @produce   application/json
// @param     body  body  request.UserHierarchyRequest  true  "人员层级查询请求"
// @success   200   {object} request.UserHierarchyResponse "层级关系数据"
// @router    /auth/user/hierarchy [post]
func UserHierarchy(c *gin.Context) {
	var form request.UserHierarchyRequest
	// 校验请求参数格式与合法性
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误:"+err.Error())
		return
	}

	// 模型对象转返回结构体的转换函数
	toInfo := func(p *models.Personnel) *request.PersonnelInfo {
		if p == nil {
			return nil
		}
		return &request.PersonnelInfo{
			ID:       p.ID,
			UserNo:   p.UserNo,
			Name:     p.Name,
			Phone:    p.Phone,
			Status:   p.Status,
			ParentID: p.ParentID,
		}
	}

	// Step 1: 根据传入用户ID查询当前人员基础信息
	var user models.Personnel
	if err := config.DB.First(&user, form.UserId).Error; err != nil {
		pkg.FailResponse(c, "人员不存在:"+err.Error())
		return
	}

	// Step 2: 递归向上查询三级上级：父级 → 祖父级 → 曾祖父级
	var parent *models.Personnel
	var grandparent *models.Personnel
	var greatGrandparent *models.Personnel

	// 判断当前人员存在父级ID时才向上查询
	if user.ParentID != nil {
		p := models.Personnel{}
		// 查询直接父级
		if err := config.DB.First(&p, *user.ParentID).Error; err == nil {
			parent = &p
			// 父级存在上级ID，继续查询祖父
			if p.ParentID != nil {
				gp := models.Personnel{}
				if err := config.DB.First(&gp, *p.ParentID).Error; err == nil {
					grandparent = &gp
					// 祖父存在上级ID，继续查询曾祖父
					if gp.ParentID != nil {
						ggp := models.Personnel{}
						if err := config.DB.First(&ggp, *gp.ParentID).Error; err == nil {
							greatGrandparent = &ggp
						}
					}
				}
			}
		}
	}

	// Step 3: 向下查询三级下级：子级 → 孙级 → 曾孙级
	// 1. 查询所有直接子级（parent_id = 当前用户ID）
	var children []models.Personnel
	config.DB.Where("parent_id = ?", form.UserId).Find(&children)

	// 提取所有子级ID，用于批量查询孙辈
	childIDs := make([]uint, 0, len(children))
	for _, c := range children {
		childIDs = append(childIDs, c.ID)
	}

	// 2. 根据子级ID批量查询全部孙辈
	var grandchildren []models.Personnel
	if len(childIDs) > 0 {
		config.DB.Where("parent_id IN ?", childIDs).Find(&grandchildren)
	}

	// 提取所有孙级ID，用于批量查询曾孙辈
	grandchildIDs := make([]uint, 0, len(grandchildren))
	for _, gc := range grandchildren {
		grandchildIDs = append(grandchildIDs, gc.ID)
	}

	// 3. 根据孙级ID批量查询全部曾孙辈
	var greatGrandchildren []models.Personnel
	if len(grandchildIDs) > 0 {
		config.DB.Where("parent_id IN ?", grandchildIDs).Find(&greatGrandchildren)
	}

	// Step 4: 组装层级返回响应体
	resp := request.UserHierarchyResponse{
		User:             toInfo(&user),            // 当前用户信息
		Parent:           toInfo(parent),           // 父级信息
		Grandparent:      toInfo(grandparent),      // 祖父级信息
		GreatGrandparent: toInfo(greatGrandparent), // 曾祖父级信息
	}

	// 组装子级列表数据
	childrenInfo := make([]request.PersonnelInfo, 0, len(children))
	for _, child := range children {
		childrenInfo = append(childrenInfo, *toInfo(&child))
	}
	resp.Children = childrenInfo

	// 组装孙级列表数据
	grandchildrenInfo := make([]request.PersonnelInfo, 0, len(grandchildren))
	for _, gc := range grandchildren {
		grandchildrenInfo = append(grandchildrenInfo, *toInfo(&gc))
	}
	resp.Grandchildren = grandchildrenInfo

	// 组装曾孙级列表数据
	greatGrandchildrenInfo := make([]request.PersonnelInfo, 0, len(greatGrandchildren))
	for _, ggc := range greatGrandchildren {
		greatGrandchildrenInfo = append(greatGrandchildrenInfo, *toInfo(&ggc))
	}
	resp.GreatGrandchildren = greatGrandchildrenInfo

	// 返回成功结果，携带完整人员层级结构
	pkg.SuccessResponse(c, resp)
}

// UserHierarchyV2 人员层级查询V2接口（上两级+下两级）
// @summary   人员上下级关系查询V2
// @description  根据用户ID和父ID查询上两级（父级、祖父级）和下两级（子级、孙级）
// @tags     后台管理接口
// @accept    application/json
// @produce   application/json
// @param     body  body  request.UserHierarchyV2Request  true  "人员层级查询V2请求"
// @success   200   {object} request.UserHierarchyV2Response "层级关系数据"
// @router    /auth/user/hierarchy/v2 [post]
func UserHierarchyV2(c *gin.Context) {
	var form request.UserHierarchyV2Request
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 模型转返回结构体
	toInfo := func(p *models.Personnel) *request.PersonnelInfo {
		if p == nil {
			return nil
		}
		return &request.PersonnelInfo{
			ID:       p.ID,
			UserNo:   p.UserNo,
			Name:     p.Name,
			Phone:    p.Phone,
			Status:   p.Status,
			ParentID: p.ParentID,
		}
	}

	// Step 1: 查询当前用户
	var user models.Personnel
	if err := config.DB.First(&user, form.UserId).Error; err != nil {
		pkg.FailResponse(c, "人员不存在: "+err.Error())
		return
	}

	// Step 2: 根据 parent_id 查询父级，再向上查祖父级（上两级）
	var parent *models.Personnel
	var grandparent *models.Personnel

	if form.ParentId > 0 {
		// 查询父级
		p := models.Personnel{}
		if err := config.DB.First(&p, form.ParentId).Error; err == nil {
			parent = &p
			// 父级还有上级 → 查询祖父级
			if p.ParentID != nil && *p.ParentID > 0 {
				gp := models.Personnel{}
				if err := config.DB.First(&gp, *p.ParentID).Error; err == nil {
					grandparent = &gp
				}
			}
		}
	}

	// Step 3: 向下查询两级：子级 → 孙级
	// 查所有直接子级（parent_id = 当前用户ID）
	var children []models.Personnel
	config.DB.Where("parent_id = ?", form.UserId).Find(&children)

	// 收集子级ID，批量查孙级
	childIDs := make([]uint, 0, len(children))
	for _, c := range children {
		childIDs = append(childIDs, c.ID)
	}

	var grandchildren []models.Personnel
	if len(childIDs) > 0 {
		config.DB.Where("parent_id IN ?", childIDs).Find(&grandchildren)
	}

	// Step 4: 组装响应
	resp := request.UserHierarchyV2Response{
		User:        toInfo(&user),
		Parent:      toInfo(parent),
		Grandparent: toInfo(grandparent),
	}

	// 子级列表
	childrenInfo := make([]request.PersonnelInfo, 0, len(children))
	for _, c := range children {
		childrenInfo = append(childrenInfo, *toInfo(&c))
	}
	resp.Children = childrenInfo

	// 孙级列表
	grandchildrenInfo := make([]request.PersonnelInfo, 0, len(grandchildren))
	for _, gc := range grandchildren {
		grandchildrenInfo = append(grandchildrenInfo, *toInfo(&gc))
	}
	resp.Grandchildren = grandchildrenInfo

	pkg.SuccessResponse(c, resp)
}

// Recommend 千人千面推荐接口
// @summary   千人千面个性化出行推荐
// @description  基于用户画像（历史订单、评价、行为模式）融合协同过滤+内容推荐+实时上下文，
//               为每位用户生成独一无二的出行推荐（目的地/出行策略/服务升级建议）
// @tags     前台功能接口
// @accept    application/json
// @produce   application/json
// @param     body  body  request.RecommendRequest  true  "推荐请求"
// @success   200   {object} pkg.PersonalizedRecommendation "个性化推荐结果"
// @router    /auth/user/recommend [post]
func Recommend(c *gin.Context) {
	var form request.RecommendRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	engine := recommend.NewRecommendEngine(config.DB,
		recommend.WithTopN(10),
		recommend.WithMinOrders(1),
		recommend.WithThreshold(0.3),
	)

	result, err := engine.GetPersonalizedRecommendations(form.UserId)
	if err != nil {
		pkg.FailResponse(c, "推荐服务暂时不可用: "+err.Error())
		return
	}

	pkg.SuccessResponse(c, result)
}
