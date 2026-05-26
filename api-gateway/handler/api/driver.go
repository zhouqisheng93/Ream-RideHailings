package api

import (
	"github.com/gin-gonic/gin"
	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/pkg"
	pbd "taxi25k/common/proto/driver"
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
