package api

import (
	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/pkg"
	pbt "taxi25k/common/proto/tracking"

	"github.com/gin-gonic/gin"
)

// response structs (replace gin.H to reduce GC)
type reportLocationResp struct {
	Msg string `json:"msg"`
}

type getTrackResp struct {
	Points interface{} `json:"points"`
	Total  int64       `json:"total"`
}

// ReportLocation 司机位置上报
// @Summary POST /api/v1/tracking/report
// @Description 司机端增量上报地理坐标，热数据写入Redis缓存，冷数据异步批量写入MySQL
// @Tags Tracking
// @Accept json
// @Produce json
// @Param body body request.ReportLocationRequest true "位置上报参数"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/tracking/report [post]
func ReportLocation(c *gin.Context) {
	var form request.ReportLocationRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.TrackingClient.ReportLocation(c, &pbt.ReportLocationReq{
		DriverId:  int64(form.DriverId),
		Longitude: form.Longitude,
		Latitude:  form.Latitude,
		Speed:     form.Speed,
		Direction: form.Direction,
		Accuracy:  form.Accuracy,
		Source:    form.Source,
		OrderId:   form.OrderId,
	})
	if err != nil {
		pkg.FailResponse(c, "位置上报失败: "+err.Error())
		return
	}

	if r.Code != 0 {
		pkg.ErrorResponse(c, int(r.Code), r.Msg)
		return
	}

	pkg.SuccessResponse(c, reportLocationResp{Msg: r.Msg})
}

// GetLatestLocation 查询司机最新位置
// @Summary GET /api/v1/tracking/location
// @Description 查询司机最新位置（优先Redis热数据，回退MySQL/司机表）
// @Tags Tracking
// @Param driver_id query int true "司机ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/tracking/location [get]
func GetLatestLocation(c *gin.Context) {
	var form request.GetLatestLocationRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.TrackingClient.GetLatestLocation(c, &pbt.GetLatestLocationReq{
		DriverId: int64(form.DriverId),
	})
	if err != nil {
		pkg.FailResponse(c, "查询位置失败: "+err.Error())
		return
	}

	if r.Code != 0 {
		pkg.ErrorResponse(c, int(r.Code), r.Msg)
		return
	}

	pkg.SuccessResponse(c, r.Location)
}

// GetTrack 查询司机历史轨迹
// @Summary GET /api/v1/tracking/track
// @Description 分页查询司机历史轨迹（MySQL冷数据）
// @Tags Tracking
// @Param driver_id query int true "司机ID"
// @Param start_time query int false "起始时间戳(毫秒)"
// @Param end_time query int false "结束时间戳(毫秒)"
// @Param page query int false "页码，默认1"
// @Param page_size query int false "每页条数，默认50，最大200"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/tracking/track [get]
func GetTrack(c *gin.Context) {
	var form request.GetTrackRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.TrackingClient.GetTrack(c, &pbt.GetTrackReq{
		DriverId:  int64(form.DriverId),
		StartTime: form.StartTime,
		EndTime:   form.EndTime,
		Page:      form.Page,
		PageSize:  form.PageSize,
	})
	if err != nil {
		pkg.FailResponse(c, "查询轨迹失败: "+err.Error())
		return
	}

	if r.Code != 0 {
		pkg.ErrorResponse(c, int(r.Code), r.Msg)
		return
	}

	pkg.SuccessResponse(c, getTrackResp{
		Points: r.Points,
		Total:  r.Total,
	})
}
