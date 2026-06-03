package api

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/pkg"
	pbd "taxi25k/common/proto/driver"

	"github.com/gin-gonic/gin"
)

// 司机注册
func DriverAdd(c *gin.Context) {
	var form request.DriverRegisterRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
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
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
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
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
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
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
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
	if driverIdStr == "" || plateNo == "" || carBrand == "" || carModel == "" {
		pkg.FailResponse(c, "参数缺失: driver_id, plate_no, car_brand, car_model 为必填")
		return
	}

	driverId := 0
	fmt.Sscanf(driverIdStr, "%d", &driverId)
	carYear := 0
	fmt.Sscanf(carYearStr, "%d", &carYear)
	seatNum := 0
	fmt.Sscanf(seatNumStr, "%d", &seatNum)
	carType := 0
	fmt.Sscanf(carTypeStr, "%d", &carType)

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

	pkg.SuccessResponse(c, gin.H{
		"car_id":   r.CarId,
		"msg":      r.Msg,
		"car_img":  carImgURL,
		"plate_no": plateNo,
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
	trigger := map[string]interface{}{
		"action":    "scan_all",
		"driver_id": form.DriverId,
	}
	if form.Scope == "driver" {
		trigger["action"] = "scan_driver"
	}

	data, _ := json.Marshal(trigger)
	if err := config.RDB.Publish(config.Ctx, "channel:remind_trigger", string(data)).Err(); err != nil {
		pkg.FailResponse(c, "发送触发信号失败: "+err.Error())
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"scope": form.Scope,
		"msg":   "提醒扫描触发信号已发送",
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

<<<<<<< HEAD

=======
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
<<<<<<< HEAD
=======
>>>>>>> master
>>>>>>> 6b48252f6ab1759d304959c82788b9b5628b8942
=======
>>>>>>> 39e6afbe72cb8488cc00d0fd7be4356d7ee638a5
