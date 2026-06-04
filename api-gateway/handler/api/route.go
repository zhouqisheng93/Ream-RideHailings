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

// GetRouteDetail 根据ID查询路线详情
func GetRouteDetail(c *gin.Context) {
	routeIDStr := c.Param("route_id")
	routeID, err := strconv.ParseUint(routeIDStr, 10, 64)
	if err != nil {
		pkg.FailResponse(c, "路线ID参数错误")
		return
	}

	var route models.FixedRoute
	if err := config.DB.Preload("Waypoints", func(db *gorm.DB) *gorm.DB {
		return db.Order("seq ASC")
	}).First(&route, routeID).Error; err != nil {
		pkg.FailResponse(c, "路线不存在")
		return
	}

	resp := request.FixedRouteDetail{
		ID:        route.ID,
		Name:      route.Name,
		StartLng:  route.StartLng,
		StartLat:  route.StartLat,
		StartAddr: route.StartAddr,
		EndLng:    route.EndLng,
		EndLat:    route.EndLat,
		EndAddr:   route.EndAddr,
		TotalDist: route.TotalDist,
		Status:    route.Status,
		Waypoints: route.Waypoints,
		CreatedAt: route.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	pkg.SuccessResponse(c, resp)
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

// ---------- 线路搜索与详情 ----------

// SearchRouteLines 通过名称/起点/终点搜索可用线路（乘客端）
//
// 接口说明：
//   - 方法：GET
//   - 路径：/auth/route-line/search
//   - 参数（Query String）：keyword（可选）、page（可选，默认1）、page_size（可选，默认10）
//   - 权限：仅乘客（RolePassenger）
//
// 搜索逻辑：
//   1. 只返回 status = 1（启用）的路线
//   2. 当 keyword 不为空时，同时对 name / start_addr / end_addr 三个字段做 LIKE 模糊匹配
//   3. 结果按 id 降序排列（最新创建的优先）
//   4. 支持分页，同时返回总数 total 供前端分页组件使用
//   5. 列表项为轻量级数据（不含途经点），只返回基本信息用于展示和选择
func SearchRouteLines(c *gin.Context) {
	var req request.SearchRouteLinesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		pkg.FailResponse(c, "参数错误: "+err.Error())
		return
	}

	// 设置分页默认值（前端传 0 或负数时使用默认值）
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	// 构建查询：仅查询启用状态的路线
	query := config.DB.Model(&models.FixedRoute{}).Where("status = ?", models.RouteStatusActive)

	// 关键字模糊搜索：匹配路线名称、起点地址、终点地址中的任意一个
	if req.Keyword != "" {
		like := "%" + req.Keyword + "%"
		query = query.Where("name LIKE ? OR start_addr LIKE ? OR end_addr LIKE ?", like, like, like)
	}

	// 查询总数（用于分页）
	var total int64
	query.Count(&total)

	// 分页查询
	var routes []models.FixedRoute
	query.Order("id DESC").
		Offset((req.Page - 1) * req.PageSize).
		Limit(req.PageSize).
		Find(&routes)

	// 组装轻量级返回结果
	var list []request.RouteLineItem
	for _, r := range routes {
		list = append(list, request.RouteLineItem{
			ID:        r.ID,
			Name:      r.Name,
			StartAddr: r.StartAddr,
			EndAddr:   r.EndAddr,
			TotalDist: r.TotalDist,
			Status:    r.Status,
		})
	}

	pkg.SuccessResponse(c, gin.H{
		"total": total,
		"page":  req.Page,
		"size":  req.PageSize,
		"list":  list,
	})
}

// GetRouteLineDetail 查看线路详情（完整路径、沿途站点及预计到达时间）
//
// 接口说明：
//   - 方法：GET
//   - 路径：/auth/route-line/detail/:route_id
//   - 参数：route_id（路径参数，路线ID）
//   - 权限：仅乘客（RolePassenger）
//
// 返回数据说明：
//   1. 基本信息：路线ID、名称、起点/终点坐标和地址
//   2. stations：按行驶顺序排列的站点列表
//      - 起点(seq=0)：出发位置，dist_from_start=0，eta=0
//      - 途经点(seq=1~N)：数据库中的 RouteWaypoint 记录
//      - 终点(seq=N+1)：到达位置
//   3. 每个站点包含：
//      - dist_from_prev：与上一站的距离（Haversine 球面直线距离，米）
//      - dist_from_start：从起点累计行驶距离（米）
//      - eta：从起点到该站的预计耗时（秒），基于 avgSpeed = 30km/h 估算
//   4. total_eta：全程预计耗时（秒）
//
// 注意：因城市道路红绿灯、拥堵等影响因素，ETA 为粗略估算值
func GetRouteLineDetail(c *gin.Context) {
	routeIDStr := c.Param("route_id")
	routeID, err := strconv.ParseUint(routeIDStr, 10, 64)
	if err != nil {
		pkg.FailResponse(c, "路线ID参数错误")
		return
	}

	// 查询路线基本信息，并预加载途经点（按顺序排序）
	var route models.FixedRoute
	if err := config.DB.Preload("Waypoints", func(db *gorm.DB) *gorm.DB {
		return db.Order("seq ASC")
	}).First(&route, routeID).Error; err != nil {
		pkg.FailResponse(c, "路线不存在")
		return
	}

	// 构建站点列表：起点(seq=0) + 途经点(seq=1..N) + 终点(seq=N+1)
	// avgSpeed: 城市道路平均行驶速度，30km/h ≈ 8.33 m/s
	// 用于根据距离估算每站的预计到达时间
	const avgSpeed = 8.33
	stations := []request.RouteStationInfo{}
	cumDist := 0         // 从起点累计行驶距离（米）
	prevLng, prevLat := route.StartLng, route.StartLat // 上一站坐标，用于计算段距离

	// 1) 添加起点（seq=0）
	// 起点没有上一站，距离和ETA均为0
	stations = append(stations, request.RouteStationInfo{
		ID:           0,
		Seq:          0,
		Lng:          route.StartLng,
		Lat:          route.StartLat,
		Address:      route.StartAddr,
		ETA:          0,
		DistFromPrev: 0,
		DistFromStart: 0,
	})

	// 2) 添加途经点（seq=1..N）
	// 遍历每个途经点，使用 Haversine 公式计算与上一站的直线距离
	for _, wp := range route.Waypoints {
		segDist := haversine(prevLng, prevLat, wp.Lng, wp.Lat)
		cumDist += int(segDist)
		stations = append(stations, request.RouteStationInfo{
			ID:           wp.ID,
			Seq:          wp.Seq,
			Lng:          wp.Lng,
			Lat:          wp.Lat,
			Address:      wp.Address,
			ETA:          0,               // 暂填0，后续统一计算
			DistFromPrev: int(segDist),
			DistFromStart: cumDist,
		})
		prevLng, prevLat = wp.Lng, wp.Lat
	}

	// 3) 添加终点（seq=N+1）
	// 计算最后一个途经点到终点的距离
	lastSegDist := haversine(prevLng, prevLat, route.EndLng, route.EndLat)
	cumDist += int(lastSegDist)
	stations = append(stations, request.RouteStationInfo{
		ID:           0,
		Seq:          len(route.Waypoints) + 1,
		Lng:          route.EndLng,
		Lat:          route.EndLat,
		Address:      route.EndAddr,
		ETA:          0,
		DistFromPrev: int(lastSegDist),
		DistFromStart: cumDist,
	})

	// 4) 统一计算每站的预计到达时间
	// 公式：ETA = 累计距离 / 平均速度
	// 起点(seq=0)的ETA保持为0，从第1站（第一个途经点）开始计算
	for i := 1; i < len(stations); i++ {
		stations[i].ETA = int(float64(stations[i].DistFromStart) / avgSpeed)
	}

	// 全程预计耗时
	totalETA := int(float64(cumDist) / avgSpeed)

	// 组装完整响应
	resp := request.RouteLineDetailResp{
		ID:        route.ID,
		Name:      route.Name,
		StartLng:  route.StartLng,
		StartLat:  route.StartLat,
		StartAddr: route.StartAddr,
		EndLng:    route.EndLng,
		EndLat:    route.EndLat,
		EndAddr:   route.EndAddr,
		TotalDist: cumDist,
		Stations:  stations,
		TotalETA:  totalETA,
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
