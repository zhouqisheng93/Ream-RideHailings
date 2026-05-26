package api

import (
	"github.com/gin-gonic/gin"
	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/pkg"
	pbo "taxi25k/common/proto/order"
)

func OrderPassengerAdd(c *gin.Context) {
	var form request.OrderPassengerAddRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.OrderClient.OrderPassengerAdd(c, &pbo.OrderPassengerAddReq{
		UserId:        int64(form.UserId),
		StatusAddress: form.StatusAddress,
		StartLng:      float32(form.StartLng),
		StartLat:      float32(form.StartLat),
		Distance:      int64(form.Distance),
		Duration:      int64(form.Duration),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}
