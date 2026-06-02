package api

import (
	"github.com/gin-gonic/gin"
	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/middleware"
	"taxi25k/common/pkg"
	pbo "taxi25k/common/proto/order"
)

// OrderPassengerAdd 乘客下单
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

// EstimatePrice 预估价格
func EstimatePrice(c *gin.Context) {
	var form request.EstimatePriceRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.OrderClient.EstimatePrice(c, &pbo.EstimatePriceReq{
		StartAddress: form.StatusAddress,
		StartLng:     form.StartLng,
		StartLat:     form.StartLat,
		EndAddress:   form.EndAddress,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

// CreateOrder 创建订单
func CreateOrder(c *gin.Context) {
	var form request.CreateOrderRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.OrderClient.CreateOrder(c, &pbo.CreateOrderReq{
		UserId:       int64(form.UserId),
		StartAddress: form.StatusAddress,
		EndAddress:   form.EndAddress,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

// GetOngoingOrders 获取进行中订单
func GetOngoingOrders(c *gin.Context) {
	var form request.GetOngoingOrdersRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	uid := middleware.GetHeaderId(c)
	r, err := config.OrderClient.GetOngoingOrders(c, &pbo.GetOngoingOrdersReq{
		UserId: int64(uid),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
	}

}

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
		SpecialNeeds:  form.SpecialNeeds,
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

// CancelOrder 取消订单
func CancelOrder(c *gin.Context) {
	var form request.CancelOrderRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	uid := middleware.GetHeaderId(c)
	r, err := config.OrderClient.CancelOrder(c, &pbo.CancelOrderReq{
		OrderNo: form.OrderNo,
		UserId:  int64(uid),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

// GetOrderDetail 获取订单详情
func GetOrderDetail(c *gin.Context) {
	var form request.GetOrderDetailRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.OrderClient.GetOrderDetail(c, &pbo.GetOrderDetailReq{
		OrderNo: form.OrderNo,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

// GetHistoryOrders 获取订单
func GetHistoryOrders(c *gin.Context) {
	var form request.GetHistoryOrdersRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	uid := middleware.GetHeaderId(c)
	r, err := config.OrderClient.GetHistoryOrders(c, &pbo.GetHistoryOrdersReq{
		UserId:   int64(uid),
		Page:     int32(form.Page),
		PageSize: int32(form.PageSize),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

// CreateComment 创建评价（乘客评价司机 / 司机评价乘客）
func CreateComment(c *gin.Context) {
	var form request.CreateCommentRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.OrderClient.CreateComment(c, &pbo.CreateCommentReq{
		OrderId:  int64(form.OrderID),
		OrderNo:  form.OrderNo,
		UserId:   int64(form.UserID),
		DriverId: int64(form.DriverID),
		Role:     int32(form.Role),
		Score:    int32(form.Score),
		Content:  form.Content,
		Tags:     form.Tags,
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

// GetComments 查询评价列表
func GetComments(c *gin.Context) {
	var form request.GetCommentsRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.OrderClient.GetComments(c, &pbo.GetCommentsReq{
		OrderId:  int64(form.OrderID),
		DriverId: int64(form.DriverID),
		UserId:   int64(form.UserID),
		Role:     int32(form.Role),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	if r.Code != 200 {
		pkg.FailResponse(c, r.Msg)
		return
	}
	pkg.SuccessResponse(c, r.List)
}

// InitiatePayment 发起支付
func InitiatePayment(c *gin.Context) {
	var form request.InitiatePaymentRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	uid := middleware.GetHeaderId(c)
	r, err := config.OrderClient.InitiatePayment(c, &pbo.InitiatePaymentReq{
		OrderNo: form.OrderNo,
		UserId:  int64(uid),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)

		return
	}
}
