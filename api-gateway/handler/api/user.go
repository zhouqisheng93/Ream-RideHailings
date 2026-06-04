package api

import (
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
