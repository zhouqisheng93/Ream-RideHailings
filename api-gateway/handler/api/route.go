package api

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/middleware"
	"taxi25k/common/models"
	"taxi25k/common/pkg"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ---------- 管理员接口 ----------

// CreateFixedRoute 创建固定路线
func CreateFixedRoute(c *gin.Context) {
	var req request.CreateFixedRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailResponse(c, "参数错误: "+err.Error())
		return
	}

	route := models.FixedRoute{
		Name:      req.Name,
		StartLng:  req.StartLng,
		StartLat:  req.StartLat,
		StartAddr: req.StartAddr,
		EndLng:    req.EndLng,
		EndLat:    req.EndLat,
		EndAddr:   req.EndAddr,
		Status:    models.RouteStatusActive,
	}

	if err := config.DB.Create(&route).Error; err != nil {
		pkg.FailResponse(c, "创建路线失败: "+err.Error())
		return
	}

	// 批量创建途经点
	for _, wp := range req.Waypoints {
		waypoint := models.RouteWaypoint{
			RouteID: route.ID,
			Seq:     wp.Seq,
			Lng:     wp.Lng,
			Lat:     wp.Lat,
			Address: wp.Address,
		}
		if err := config.DB.Create(&waypoint).Error; err != nil {
			pkg.FailResponse(c, "创建途经点失败: "+err.Error())
			return
		}
	}

	// 更新总里程（粗略计算：起->途经点->终点的直线距离累加）
	totalDist := calcRouteDist(req.StartLng, req.StartLat, req.EndLng, req.EndLat, req.Waypoints)
	config.DB.Model(&route).Update("total_dist", totalDist)

	pkg.SuccessResponse(c, gin.H{
		"route_id":   route.ID,
		"total_dist": totalDist,
	})
}

// UpdateFixedRoute 更新固定路线
func UpdateFixedRoute(c *gin.Context) {
	var req request.UpdateFixedRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailResponse(c, "参数错误: "+err.Error())
		return
	}

	var route models.FixedRoute
	if err := config.DB.First(&route, req.RouteID).Error; err != nil {
		pkg.FailResponse(c, "路线不存在")
		return
	}

	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.StartLng != 0 {
		updates["start_lng"] = req.StartLng
	}
	if req.StartLat != 0 {
		updates["start_lat"] = req.StartLat
	}
	if req.StartAddr != "" {
		updates["start_addr"] = req.StartAddr
	}
	if req.EndLng != 0 {
		updates["end_lng"] = req.EndLng
	}
	if req.EndLat != 0 {
		updates["end_lat"] = req.EndLat
	}
	if req.EndAddr != "" {
		updates["end_addr"] = req.EndAddr
	}
	if req.Status != 0 {
		updates["status"] = req.Status
	}

	if len(updates) > 0 {
		if err := config.DB.Model(&route).Updates(updates).Error; err != nil {
			pkg.FailResponse(c, "更新路线失败: "+err.Error())
			return
		}
	}

	// 如果有途经点数据，先删后插
	if len(req.Waypoints) > 0 {
		config.DB.Where("route_id = ?", req.RouteID).Delete(&models.RouteWaypoint{})
		for _, wp := range req.Waypoints {
			config.DB.Create(&models.RouteWaypoint{
				RouteID: req.RouteID,
				Seq:     wp.Seq,
				Lng:     wp.Lng,
				Lat:     wp.Lat,
				Address: wp.Address,
			})
		}
	}

	pkg.SuccessResponse(c, gin.H{"msg": "更新成功"})
}

// DeleteFixedRoute 删除固定路线
func DeleteFixedRoute(c *gin.Context) {
	var req request.DeleteFixedRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailResponse(c, "参数错误: "+err.Error())
		return
	}

	// 删除途经点
	config.DB.Where("route_id = ?", req.RouteID).Delete(&models.RouteWaypoint{})
	// 删除路线
	if err := config.DB.Delete(&models.FixedRoute{}, req.RouteID).Error; err != nil {
		pkg.FailResponse(c, "删除失败: "+err.Error())
		return
	}

	pkg.SuccessResponse(c, gin.H{"msg": "删除成功"})
}

// ListFixedRoutes 查询所有固定路线
func ListFixedRoutes(c *gin.Context) {
	var routes []models.FixedRoute
	config.DB.Preload("Waypoints", func(db *gorm.DB) *gorm.DB {
		return db.Order("seq ASC")
	}).Order("id DESC").Find(&routes)

	var list []request.FixedRouteDetail
	for _, r := range routes {
		list = append(list, request.FixedRouteDetail{
			ID:        r.ID,
			Name:      r.Name,
			StartLng:  r.StartLng,
			StartLat:  r.StartLat,
			StartAddr: r.StartAddr,
			EndLng:    r.EndLng,
			EndLat:    r.EndLat,
			EndAddr:   r.EndAddr,
			TotalDist: r.TotalDist,
			Status:    r.Status,
			Waypoints: r.Waypoints,
			CreatedAt: r.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	pkg.SuccessResponse(c, gin.H{
		"total": len(list),
		"list":  list,
	})
}

// AssignRouteToOrder 为订单分配固定路线
func AssignRouteToOrder(c *gin.Context) {
	var req request.AssignRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailResponse(c, "参数错误: "+err.Error())
		return
	}

	// 校验路线存在
	var route models.FixedRoute
	if err := config.DB.First(&route, req.RouteID).Error; err != nil {
		pkg.FailResponse(c, "路线不存在")
		return
	}
	if route.Status != models.RouteStatusActive {
		pkg.FailResponse(c, "路线已禁用")
		return
	}

	now := time.Now()
	assignment := models.RouteAssignment{
		OrderID:   req.OrderID,
		DriverID:  req.DriverID,
		RouteID:   req.RouteID,
		Status:    models.AssignStatusInProgress,
		StartedAt: &now,
	}

	if err := config.DB.Create(&assignment).Error; err != nil {
		pkg.FailResponse(c, "分配失败: "+err.Error())
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"assignment_id": assignment.ID,
		"msg":           "路线分配成功",
	})
}

// ---------- 司机接口 ----------

// GetDriverCurrentRoute 查询当前分配的路线
func GetDriverCurrentRoute(c *gin.Context) {
	driverID := middleware.GetHeaderId(c)

	var assignment models.RouteAssignment
	if err := config.DB.Where("driver_id = ? AND status = ?",
		driverID, models.AssignStatusInProgress).
		Order("id DESC").First(&assignment).Error; err != nil {
		pkg.FailResponse(c, "暂无进行中的路线分配")
		return
	}

	var route models.FixedRoute
	config.DB.Preload("Waypoints", func(db *gorm.DB) *gorm.DB {
		return db.Order("seq ASC")
	}).First(&route, assignment.RouteID)

	resp := request.DriverRouteResponse{
		AssignmentID:     assignment.ID,
		RouteID:          route.ID,
		RouteName:        route.Name,
		StartLng:         route.StartLng,
		StartLat:         route.StartLat,
		EndLng:           route.EndLng,
		EndLat:           route.EndLat,
		Waypoints:        route.Waypoints,
		AssignmentStatus: assignment.Status,
	}

	pkg.SuccessResponse(c, resp)
}

// ReportRouteProgress 上报路线行驶进度，检测偏离
func ReportRouteProgress(c *gin.Context) {
	driverID := middleware.GetHeaderId(c)
	var req request.ReportRouteProgressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailResponse(c, "参数错误: "+err.Error())
		return
	}

	// 查找当前分配
	var assignment models.RouteAssignment
	if err := config.DB.Where("driver_id = ? AND status = ?",
		driverID, models.AssignStatusInProgress).
		Order("id DESC").First(&assignment).Error; err != nil {
		pkg.FailResponse(c, "暂无进行中的路线分配")
		return
	}

	// 获取路线和途经点
	var route models.FixedRoute
	config.DB.Preload("Waypoints", func(db *gorm.DB) *gorm.DB {
		return db.Order("seq ASC")
	}).First(&route, assignment.RouteID)

	// 检测偏离（距路线最近点的距离 > 200m 视为偏离）
	deviated, minDist := checkDeviation(req.CurrentLng, req.CurrentLat, &route)
	status := models.AssignStatusInProgress
	msg := "行驶正常"
	if deviated {
		status = models.AssignStatusDeviated
		msg = fmt.Sprintf("已偏离路线，距路线 %.0f 米", minDist)
	}

	// 更新分配状态
	config.DB.Model(&assignment).Update("status", status)

	pkg.SuccessResponse(c, gin.H{
		"assignment_status": status,
		"msg":               msg,
		"min_distance_m":    int(minDist),
		"current_lng":       req.CurrentLng,
		"current_lat":       req.CurrentLat,
	})
}

// ---------- 乘客接口 ----------

// GetOrderRoute 查看订单的固定路线
func GetOrderRoute(c *gin.Context) {
	orderIDStr := c.Param("order_id")
	orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
	if err != nil {
		pkg.FailResponse(c, "订单ID参数错误")
		return
	}

	var assignment models.RouteAssignment
	if err := config.DB.Where("order_id = ?", orderID).
		Order("id DESC").First(&assignment).Error; err != nil {
		pkg.FailResponse(c, "该订单未分配固定路线")
		return
	}

	var route models.FixedRoute
	config.DB.Preload("Waypoints", func(db *gorm.DB) *gorm.DB {
		return db.Order("seq ASC")
	}).First(&route, assignment.RouteID)

	resp := request.DriverRouteResponse{
		AssignmentID:     assignment.ID,
		RouteID:          route.ID,
		RouteName:        route.Name,
		StartLng:         route.StartLng,
		StartLat:         route.StartLat,
		EndLng:           route.EndLng,
		EndLat:           route.EndLat,
		Waypoints:        route.Waypoints,
		AssignmentStatus: assignment.Status,
	}

	pkg.SuccessResponse(c, resp)
}

// ---------- 工具函数 ----------

// haversine 计算两点间的球面距离（米）
func haversine(lng1, lat1, lng2, lat2 float64) float64 {
	const R = 6371000 // 地球半径（米）
	dLng := (lng2 - lng1) * math.Pi / 180
	dLat := (lat2 - lat1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * R * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

// calcRouteDist 计算路线总里程（起->途经点->终的直线累加）
func calcRouteDist(startLng, startLat, endLng, endLat float64, waypoints []request.RouteWaypointReq) int {
	total := 0.0
	prevLng, prevLat := startLng, startLat
	for _, wp := range waypoints {
		total += haversine(prevLng, prevLat, wp.Lng, wp.Lat)
		prevLng, prevLat = wp.Lng, wp.Lat
	}
	total += haversine(prevLng, prevLat, endLng, endLat)
	return int(total)
}

// checkDeviation 检测司机是否偏离路线（距路线任意线段 > 阈值 200m）
func checkDeviation(lng, lat float64, route *models.FixedRoute) (bool, float64) {
	const threshold = 200.0 // 阈值 200 米

	// 收集所有路径点：起点 + 途经点 + 终点
	points := []struct{ lng, lat float64 }{
		{lng: route.StartLng, lat: route.StartLat},
	}
	for _, wp := range route.Waypoints {
		points = append(points, struct{ lng, lat float64 }{lng: wp.Lng, lat: wp.Lat})
	}
	points = append(points, struct{ lng, lat float64 }{lng: route.EndLng, lat: route.EndLat})

	// 计算到所有线段的最短距离
	minDist := math.MaxFloat64
	for i := 0; i < len(points)-1; i++ {
		dist := pointToSegmentDist(lng, lat,
			points[i].lng, points[i].lat,
			points[i+1].lng, points[i+1].lat)
		if dist < minDist {
			minDist = dist
		}
	}

	return minDist > threshold, minDist
}

// pointToSegmentDist 点到线段的最短距离（米）
func pointToSegmentDist(px, py, ax, ay, bx, by float64) float64 {
	dx := bx - ax
	dy := by - ay
	if dx == 0 && dy == 0 {
		return haversine(px, py, ax, ay)
	}
	// 计算投影比例 t
	t := ((px-ax)*dx + (py-ay)*dy) / (dx*dx + dy*dy)
	if t < 0 {
		return haversine(px, py, ax, ay)
	}
	if t > 1 {
		return haversine(px, py, bx, by)
	}
	// 投影点坐标
	projX := ax + t*dx
	projY := ay + t*dy
	return haversine(px, py, projX, projY)
}
