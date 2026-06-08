package api

import (
	"encoding/json"
	"fmt"
	"log" // 日志记录，用于运维审计
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/pkg"
	pbd "taxi25k/common/proto/driver"

	"github.com/gin-gonic/gin"
)

// response structs (avoid gin.H/map allocation)
type carRegisterResp struct {
	CarID   int64  `json:"car_id"`
	Msg     string `json:"msg"`
	CarImg  string `json:"car_img"`
	PlateNo string `json:"plate_no"`
}

type triggerRemindResp struct {
	Scope string `json:"scope"`
	Msg   string `json:"msg"`
}

// 司机注册
func DriverAdd(c *gin.Context) {
	var form request.DriverRegisterRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数缺失")
		return
	}

	r, err := config.DriverClient.DriverAdd(c, &pbd.DriverAddReq{
		UserId:        int64(form.UserId),
		Name:          form.Name,
		Phone:         form.Phone,
		IdCard:        form.IdCard,
		DriverLicense: form.DriverLicense,
		CarId:         int64(form.CarId),
		CarNo:         form.CarNo,
		CarType:       int64(form.CarType),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

func DriverAudit(c *gin.Context) {
	var form request.DriverAuditRequest
	// 绑定请求参数
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数缺失")
		return
	}

	// 调用 gRPC 客户端
	r, err := config.DriverClient.DriverAudit(c, &pbd.DriverAuditRequest{
		DriverId: int32(form.DriverId),
		Status:   int32(form.Status),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

func DriverUpdateLocation(c *gin.Context) {
	var form request.DriverUpdateLocationRequest
	// 绑定请求参数
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数缺失")
		return
	}

	// 调用 gRPC 客户端
	r, err := config.DriverClient.DriverUpdateLocation(c, &pbd.DriverUpdateLocationRequest{
		DriverId:   int32(form.DriverId),
		CurrentLng: form.CurrentLng,
		CurrentLat: form.CurrentLat,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

func DriverList(c *gin.Context) {
	var form request.DriverListRequest
	// 绑定请求参数
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数缺失")
		return
	}

	// 调用 gRPC 客户端
	r, err := config.DriverClient.DriverList(c, &pbd.DriverListRequest{
		Page:     int32(form.Page),
		PageSize: int32(form.PageSize),
		Name:     form.Name,
		Phone:    form.Phone,
		Status:   int32(form.Status),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

// CarRegister 车辆信息备案
// 支持上传车辆外观照片到七牛云，同时提交品牌、型号、颜色、车牌号
func CarRegister(c *gin.Context) {
	driverIdStr := c.PostForm("driver_id")
	plateNo := c.PostForm("plate_no")
	carBrand := c.PostForm("car_brand")
	carModel := c.PostForm("car_model")
	carColor := c.PostForm("car_color")
	carYearStr := c.PostForm("car_year")
	seatNumStr := c.PostForm("seat_num")
	carTypeStr := c.PostForm("car_type")

	// 校验必填字段
	if driverIdStr == "" || plateNo == "" || carBrand == "" {
		pkg.FailResponse(c, "参数缺失: driver_id, plate_no, car_brand 为必填")
		return
	}

	driverId, _ := strconv.Atoi(driverIdStr)
	carYear, _ := strconv.Atoi(carYearStr)
	seatNum, _ := strconv.Atoi(seatNumStr)
	carType, _ := strconv.Atoi(carTypeStr)

	if driverId <= 0 {
		pkg.FailResponse(c, "driver_id 格式错误")
		return
	}

	// 处理车辆外观照片上传（可选）
	carImgURL := ""
	file, err := c.FormFile("car_img")
	if err == nil {
		// 校验文件大小（最大10MB）
		if file.Size > 10*1024*1024 {
			pkg.FailResponse(c, "照片文件大小不能超过10MB")
			return
		}
		// 校验文件扩展名
		ext := strings.ToLower(filepath.Ext(file.Filename))
		allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".bmp": true}
		if !allowedExts[ext] {
			pkg.FailResponse(c, "不支持的文件格式，仅支持 jpg/jpeg/png/bmp")
			return
		}
		// 上传到七牛云
		key := fmt.Sprintf("cars/%d/%s_%d%s", driverId, "car_img", time.Now().UnixMilli(), ext)
		uploader := pkg.NewQiniuUploader()
		carImgURL, err = uploader.UploadFile(file, key)
		if err != nil {
			pkg.FailResponse(c, "照片上传到云存储失败: "+err.Error())
			return
		}
	}

	// 调用 gRPC 保存车辆信息
	r, err := config.DriverClient.CarRegister(c, &pbd.CarRegisterReq{
		DriverId:  int64(driverId),
		PlateNo:   plateNo,
		CarBrand:  carBrand,
		CarModel:  carModel,
		CarColor:  carColor,
		CarYear:   int32(carYear),
		SeatNum:   int32(seatNum),
		CarType:   int32(carType),
		CarImgUrl: carImgURL,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	if r.Code != 200 {
		pkg.FailResponse(c, r.Msg)
		return
	}

	pkg.SuccessResponse(c, carRegisterResp{
		CarID:   r.CarId,
		Msg:     r.Msg,
		CarImg:  carImgURL,
		PlateNo: plateNo,
	})
}

// ComplianceAudit 统一合规审核
func ComplianceAudit(c *gin.Context) {
	var form request.ComplianceAuditRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.DriverClient.ComplianceAudit(c, &pbd.ComplianceAuditReq{
		DriverId:     int64(form.DriverId),
		AuditAction:  int32(form.AuditAction),
		RejectReason: form.RejectReason,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	if r.Code != 200 {
		pkg.FailResponse(c, r.Msg)
		return
	}
	pkg.SuccessResponse(c, r)
}

// TriggerRemind 手动触发车辆到期提醒扫描
// scope=all: 全量扫描所有车辆; scope=driver: 扫描指定司机
func TriggerRemind(c *gin.Context) {
	var form request.TriggerRemindRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	if form.Scope == "driver" && form.DriverId <= 0 {
		pkg.FailResponse(c, "指定司机扫描时必须填写 driver_id")
		return
	}

	// 通过 Redis Pub/Sub 向 remind_srv 发送触发信号
	type remindTrigger struct {
		Action   string `json:"action"`
		DriverId int    `json:"driver_id"`
	}
	trigger := remindTrigger{
		Action:   "scan_all",
		DriverId: form.DriverId,
	}
	if form.Scope == "driver" {
		trigger.Action = "scan_driver"
	}

	data, _ := json.Marshal(trigger)
	if err := config.RDB.Publish(config.Ctx, "channel:remind_trigger", string(data)).Err(); err != nil {
		pkg.FailResponse(c, "发送触发信号失败: "+err.Error())
		return
	}

	pkg.SuccessResponse(c, triggerRemindResp{
		Scope: form.Scope,
		Msg:   "提醒扫描触发信号已发送",
	})
}

// ComplianceStatus 查询合规审核状态
func ComplianceStatus(c *gin.Context) {
	var form request.ComplianceStatusRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.DriverClient.ComplianceStatus(c, &pbd.ComplianceStatusReq{
		DriverId: int64(form.DriverId),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	if r.Code != 200 {
		pkg.FailResponse(c, r.Msg)
		return
	}
	pkg.SuccessResponse(c, r)
}

// ==================== 新增：司机路线变更通知 ====================

// UpdateDriverRouteNotification 司机路线变更通知接口（update_driver_route_notification）
// @summary   实时向司机提供最新的路线变更建议
// @description  接收驾驶员ID+坐标+障碍物类型，返回避让路线轨迹点、变道指令和预计节省时间
// @tags     司机端核心功能
// @accept    application/json
// @produce   application/json
// @param     body  body  request.DriverRouteNotificationRequest  true  "路线变更通知请求"
// @router    /auth/driver/route/notification [post]
func UpdateDriverRouteNotification(c *gin.Context) {
	// --- Step 1: 绑定请求参数 ---
	var form request.DriverRouteNotificationRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// --- Step 2: 调用司机路线通知微服务 gRPC ---
	routeClient := pkg.NewDriverRouteNotificationClient(config.DriverConn)
	rpcResp, err := routeClient.UpdateDriverRouteNotification(c, &pkg.DriverRouteNotificationReq{
		DriverId:     form.DriverId,
		CurrentLng:   form.CurrentLng,
		CurrentLat:   form.CurrentLat,
		ObstacleType: form.ObstacleType,
		City:         form.City,
	})
	if err != nil {
		pkg.FailResponse(c, "路线通知服务暂时不可用: "+err.Error())
		return
	}
	if rpcResp.Code != 200 {
		pkg.FailResponse(c, rpcResp.Msg)
		return
	}

	// --- Step 3: 返回路线变更建议完整数据 ---
	pkg.SuccessResponse(c, gin.H{
		"suggested_waypoints":       rpcResp.SuggestedWaypoints,
		"estimated_time_saved_min":  rpcResp.EstimatedTimeSavedMin,
		"lane_change_instruction":   rpcResp.LaneChangeInstruction,
		"hazard_points":             rpcResp.HazardPoints,
		"alternative_routes":        rpcResp.AlternativeRoutes,
		"obstacle_type":             rpcResp.ObstacleType,
	})

	// 日志记录
	log.Printf("[司机路线通知] driverId=%d city=%s obstacle=%s hazards=%d waypoints=%d saved=%dm",
		form.DriverId, form.City, form.ObstacleType,
		len(rpcResp.HazardPoints), len(rpcResp.SuggestedWaypoints), rpcResp.EstimatedTimeSavedMin)
}

// ==================== 新增：紧急标准验证 ====================

// VerifyEmergencyStandards 紧急标准验证接口（verify_emergency_standards）
// @summary   在极端天气下强制核验车辆及权限
// @description  验证车辆驱动类型（四驱）、驾龄（≥5年）、应急物资储备状态，通过后允许接单
// @tags     司机端安全验证
// @accept    application/json
// @produce   application/json
// @param     body  body  request.EmergencyVerifyRequest  true  "紧急验证请求"
// @router    /auth/driver/emergency/verify [post]
func VerifyEmergencyStandards(c *gin.Context) {
	// --- Step 1: 绑定请求参数 ---
	var form request.EmergencyVerifyRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// --- Step 2: 调用紧急验证微服务 gRPC ---
	verifyClient := pkg.NewEmergencyVerifyClient(config.DriverConn)
	rpcResp, err := verifyClient.VerifyEmergencyStandards(c, &pkg.EmergencyVerifyReq{
		DriverId:              form.DriverId,
		VehicleDriveType:      form.VehicleDriveType,
		EmergencySuppliesReady: form.EmergencySuppliesReady,
		WeatherAlertLevel:     form.WeatherAlertLevel,
		City:                  form.City,
	})
	if err != nil {
		pkg.FailResponse(c, "紧急验证服务暂时不可用: "+err.Error())
		return
	}
	if rpcResp.Code != 200 {
		pkg.FailResponse(c, rpcResp.Msg)
		return
	}

	// --- Step 3: 返回验证结果 ---
	pkg.SuccessResponse(c, gin.H{
		"can_accept_orders":    rpcResp.CanAcceptOrders,
		"reason":               rpcResp.Reason,
		"requirements_passed":  rpcResp.RequirementsPassed,
		"requirements_failed":  rpcResp.RequirementsFailed,
		"driving_years":        rpcResp.DrivingYears,
		"vehicle_drive_type":   rpcResp.VehicleDriveType,
		"weather_tips":         rpcResp.WeatherTips,
	})

	// 日志记录
	log.Printf("[紧急验证] driverId=%d city=%s weather=%s canAccept=%v passed=%d failed=%d",
		form.DriverId, form.City, form.WeatherAlertLevel,
		rpcResp.CanAcceptOrders, len(rpcResp.RequirementsPassed), len(rpcResp.RequirementsFailed))
}

// TriggerRemind 手动触发车辆到期提醒扫描
// scope=all: 全量扫描所有车辆; scope=driver: 扫描指定司机
//func TriggerRemind(c *gin.Context) {
//	var form request.TriggerRemindRequest
//	if err := c.ShouldBind(&form); err != nil {
//		pkg.FailResponse(c, "请求参数错误: "+err.Error())
//		return
//	}
//
//	if form.Scope == "driver" && form.DriverId <= 0 {
//		pkg.FailResponse(c, "指定司机扫描时必须填写 driver_id")
//		return
//	}
//
//	// 通过 Redis Pub/Sub 向 remind_srv 发送触发信号
//	trigger := map[string]interface{}{
//		"action":    "scan_all",
//		"driver_id": form.DriverId,
//	}
//	if form.Scope == "driver" {
//		trigger["action"] = "scan_driver"
//	}
//
//	data, _ := json.Marshal(trigger)
//	if err := config.RDB.Publish(config.Ctx, "channel:remind_trigger", string(data)).Err(); err != nil {
//		pkg.FailResponse(c, "发送触发信号失败: "+err.Error())
//		return
//	}
//
//	pkg.SuccessResponse(c, gin.H{
//		"scope":   form.Scope,
//		"msg":     "提醒扫描触发信号已发送",
//	})
//}
//
//
