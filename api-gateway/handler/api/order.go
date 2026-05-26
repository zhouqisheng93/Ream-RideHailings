package api

import (
	"github.com/gin-gonic/gin"
	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/pkg"
	pbo "taxi25k/common/proto/order"
)

func TripPublish(c *gin.Context) {
	var form request.TripPublishRequest

	// 1. 绑定请求参数
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	// 2. 调用 order-srv 的 gRPC 接口
	resp, err := config.OrderClient.TripPublish(c, &pbo.TripPublishRequest{
		UserId:        int64(form.UserId),
		DepartureTime: form.DepartureTime,
		// 修正：把地址字符串包装成 proto 的 *Point 结构体
		StartPoint: &pbo.Point{
			Desc: form.StartAddress, // 起点地址文本
		},
		EndPoint: &pbo.Point{
			Desc: form.EndAddress, // 终点地址文本
		},
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, resp)
		return
	}
}
