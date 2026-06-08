package api

import (
	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/pkg"
	pbp "taxi25k/common/proto/personnel"

	"github.com/gin-gonic/gin"
)

// ===================== 人员详情 =====================

// GetPersonnelDetail 获取人员详情（含角色、司机/乘客扩展信息）
func GetPersonnelDetail(c *gin.Context) {
	var form request.GetPersonnelDetailRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.PersonnelClient.GetPersonnelDetail(c, &pbp.GetPersonnelDetailReq{
		Id: form.Id,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	pkg.SuccessResponse(c, r)
}

// ===================== 乘客端：资料更新 =====================

// UpdatePassengerProfile 乘客资料更新（姓名、联系方式、常用地址、支付偏好）
func UpdatePassengerProfile(c *gin.Context) {
	var form request.UpdatePassengerProfileRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 构建常用地址列表
	commonAddresses := make([]*pbp.CommonAddress, 0, len(form.CommonAddresses))
	for _, addr := range form.CommonAddresses {
		commonAddresses = append(commonAddresses, &pbp.CommonAddress{
			Label:   addr.Label,
			Address: addr.Address,
			Lat:     addr.Lat,
			Lng:     addr.Lng,
		})
	}

	r, err := config.PersonnelClient.UpdatePassengerProfile(c, &pbp.UpdatePassengerProfileReq{
		UserId:            form.UserId,
		Name:              form.Name,
		Phone:             form.Phone,
		Email:             form.Email,
		CommonAddresses:   commonAddresses,
		PaymentPreference: form.PaymentPreference,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	pkg.SuccessResponse(c, r)
}

// ===================== 司机端：资质提交 =====================

// SubmitDriverAuth 司机资质提交（注册与资质信息提交，触发审核流程）
func SubmitDriverAuth(c *gin.Context) {
	var form request.SubmitDriverAuthRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.PersonnelClient.SubmitDriverAuth(c, &pbp.SubmitDriverAuthReq{
		DriverId:      form.DriverId,
		DriverName:    form.DriverName,
		IdCardNumber:  form.IdCardNumber,
		LicenseDetail: form.LicenseDetail,
		CarNo:         form.CarNo,
		CarModel:      form.CarModel,
		DriverType:    form.DriverType,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	pkg.SuccessResponse(c, r)
}

// ===================== 司机端：状态变更 =====================

// UpdateDriverStatus 司机状态变更（在线/离线/接单中）
func UpdateDriverStatus(c *gin.Context) {
	var form request.UpdateDriverStatusRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.PersonnelClient.UpdateDriverStatus(c, &pbp.UpdateDriverStatusReq{
		DriverId:      form.DriverId,
		CurrentStatus: form.CurrentStatus,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	pkg.SuccessResponse(c, r)
}
