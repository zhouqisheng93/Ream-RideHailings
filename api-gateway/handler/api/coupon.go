package api

import (
	"net/http"
	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/pkg"
	"time"

	"github.com/gin-gonic/gin"

	couponPb "taxi25k/common/proto/coupon"
)

func CouponAdd(c *gin.Context) {
	var form request.CouponAdd
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}

	var pbTimeRanges []*couponPb.TimeRange
	for _, tr := range form.TimeLocationRule.TimeRange {
		pbTimeRanges = append(pbTimeRanges, &couponPb.TimeRange{
			Start: tr.Start,
			End:   tr.End,
		})
	}

	// 2. 组装成 couponPb.TimeLocationRule
	pbRule := &couponPb.TimeLocationRule{
		Cities:     form.TimeLocationRule.Cities,
		Areas:      form.TimeLocationRule.Areas,
		TimeRanges: pbTimeRanges,
		CarTypes:   form.TimeLocationRule.CarTypes,
	}

	res, err := config.CouponClient.CouponAdd(c, &couponPb.CouponAddReq{
		Name:             form.Name,
		Type:             form.Type,
		Value:            form.Value,
		MinAmount:        form.MinAmount,
		TimeLocationRule: pbRule,
		IssueCount:       form.IssueCount,
		Status:           form.Status,
	})

	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}

	pkg.SuccessResponse(c, res)
}

func CouponIssue(c *gin.Context) {
	var form request.CouponIssue
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}

	expireTime, err1 := time.ParseInLocation(time.DateTime, form.ExpireTime, time.Local)
	if err1 != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "时间格式错误，正确格式：2006-01-02 15:04:05",
		})
		return
	}

	expireTimeStr := expireTime.Format(time.DateTime)

	res, err := config.CouponClient.CouponIssue(c, &couponPb.CouponIssueReq{
		UserId:         form.UserID,
		TimeLocationId: form.TimeLocationID,
		ExpireTime:     expireTimeStr,
		SourceType:     form.SourceType,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}

	pkg.SuccessResponse(c, res)
}

func CouponDisplay(c *gin.Context) {
	var form request.CouponDisplay
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}

	res, err := config.CouponClient.CouponDisplay(c, &couponPb.CouponDisplayReq{
		UserId:     form.UserID,
		Name:       form.Name,
		SourceType: form.SourceType,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}

	pkg.SuccessResponse(c, res)
}

func CouponValidate(c *gin.Context) {
	var form request.CouponValidate
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}

	res, err := config.CouponClient.CouponValidate(c, &couponPb.CouponValidateReq{
		UserId:         form.UserID,
		CouponRecordId: form.CouponRecordID,
		OrderAmount:    form.OrderAmount,
		StartCity:      form.StartCity,
		EndCity:        form.EndCity,
		StartArea:      form.StartArea,
		EndArea:        form.EndArea,
		CarType:        form.CarType,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}

	pkg.SuccessResponse(c, res)
}

func CouponCollection(c *gin.Context) {
	var form request.CouponCollection
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}

	res, err := config.CouponClient.CouponCollection(c, &couponPb.CouponCollectionReq{
		UserId:         form.UserID,
		TimeLocationId: form.TimeLocationID,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}

	pkg.SuccessResponse(c, res)
}

func CouponSharing(c *gin.Context) {
	var form request.CouponSharing
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}

	res, err := config.CouponClient.CouponSharing(c, &couponPb.CouponSharingReq{
		UserId:         form.UserID,
		TimeLocationId: form.TimeLocationID,
		RecipientId:    form.RecipientId,
		Remark:         form.Remark,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}

	pkg.SuccessResponse(c, res)
}
