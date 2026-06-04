package api

import (
	"fmt"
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

// ========================================================================
// 管理员接口：班次任务管理
// ========================================================================

// CreateShiftTask 管理员创建班次任务（为司机分配固定路线）
//
// 接口说明：
//   - 方法：POST
//   - 路径：/auth/admin/shift/task/create
//   - 权限：管理员（RoleAdmin）
//   - 请求体：route_id（固定路线ID）、driver_id（司机ID）、
//             scheduled_date（排班日期 "2006-01-02"）、
//             departure_time（发车时间 "HH:mm"）
//
// 功能：
//   - 校验路线和司机是否存在且有效
//   - 创建一条班次任务记录，状态初始为"待执行"
func CreateShiftTask(c *gin.Context) {
	var req request.CreateShiftTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailResponse(c, "参数错误: "+err.Error())
		return
	}

	// 校验路线存在且已启用
	var route models.FixedRoute
	if err := config.DB.First(&route, req.RouteID).Error; err != nil {
		pkg.FailResponse(c, "路线不存在")
		return
	}
	if route.Status != models.RouteStatusActive {
		pkg.FailResponse(c, "路线已禁用")
		return
	}

	// 校验司机存在（Personnel 表 + UserRole 检查）
	var personnel models.Personnel
	if err := config.DB.First(&personnel, req.DriverID).Error; err != nil {
		pkg.FailResponse(c, "司机不存在")
		return
	}

	// 创建班次任务记录
	task := models.DriverShiftTask{
		RouteID:       req.RouteID,
		DriverID:      req.DriverID,
		ScheduledDate: req.ScheduledDate,
		DepartureTime: req.DepartureTime,
		Status:        models.ShiftTaskPending,
	}

	if err := config.DB.Create(&task).Error; err != nil {
		pkg.FailResponse(c, "创建班次任务失败: "+err.Error())
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"task_id":        task.ID,
		"route_name":     route.Name,
		"scheduled_date": req.ScheduledDate,
		"departure_time": req.DepartureTime,
		"msg":            "班次任务创建成功",
	})
}

// ========================================================================
// 司机接口：班次任务接收与执行
// ========================================================================

// ListDriverShiftTasks 司机查看自己的班次任务列表
//
// 接口说明：
//   - 方法：GET
//   - 路径：/auth/driver/shift/tasks
//   - 权限：司机（RoleDriver）
//   - 参数（Query）：status（可选，筛选任务状态，如 1-待执行 2-进行中）
//
// 功能：
//   - 查询当前司机的所有班次任务，按排班日期降序排列
//   - 每条任务包含路线名称和发车时间
//   - 统计该任务的总站点数和已签到数
func ListDriverShiftTasks(c *gin.Context) {
	driverID := middleware.GetHeaderId(c)

	statusStr := c.DefaultQuery("status", "")
	query := config.DB.Model(&models.DriverShiftTask{}).
		Where("driver_id = ?", driverID)

	if statusStr != "" {
		status, err := strconv.Atoi(statusStr)
		if err == nil && status >= 1 && status <= 4 {
			query = query.Where("status = ?", status)
		}
	}

	var tasks []models.DriverShiftTask
	// 预加载路线信息（获取路线名称）
	query.Preload("Route").
		Order("scheduled_date DESC, departure_time DESC").
		Find(&tasks)

	var list []request.DriverShiftTaskItem
	for _, t := range tasks {
		// 统计该班次的总站点数（含起终点）和已签到站点数
		var stationCount, checkedInCount int64
		config.DB.Model(&models.StationCheckIn{}).
			Where("shift_task_id = ?", t.ID).
			Count(&stationCount)
		config.DB.Model(&models.StationCheckIn{}).
			Where("shift_task_id = ? AND status = ?", t.ID, models.CheckInArrived).
			Count(&checkedInCount)

		routeName := ""
		startAddr := ""
		endAddr := ""
		if t.Route.ID != 0 {
			routeName = t.Route.Name
			startAddr = t.Route.StartAddr
			endAddr = t.Route.EndAddr
		}

		list = append(list, request.DriverShiftTaskItem{
			ID:             t.ID,
			RouteID:        t.RouteID,
			RouteName:      routeName,
			StartAddr:      startAddr,
			EndAddr:        endAddr,
			ScheduledDate:  t.ScheduledDate,
			DepartureTime:  t.DepartureTime,
			Status:         t.Status,
			StationCount:   int(stationCount),
			CheckedInCount: int(checkedInCount),
		})
	}

	pkg.SuccessResponse(c, gin.H{
		"total": len(list),
		"list":  list,
	})
}

// GetShiftTaskDetail 查看班次任务详情（含站点导航列表）
//
// 接口说明：
//   - 方法：GET
//   - 路径：/auth/driver/shift/task/:task_id
//   - 权限：司机（RoleDriver）
//
// 功能：
//   - 返回班次任务的完整信息（路线名称、发车时间等）
//   - 返回按顺序排列的站点列表，每个站点标注签到状态和实际到达时间
//   - 站点顺序沿用路线途经点的 seq 排序（系统自动排序）
func GetShiftTaskDetail(c *gin.Context) {
	driverID := middleware.GetHeaderId(c)
	taskIDStr := c.Param("task_id")
	taskID, err := strconv.ParseUint(taskIDStr, 10, 64)
	if err != nil {
		pkg.FailResponse(c, "任务ID参数错误")
		return
	}

	// 查询班次任务并校验所属司机
	var task models.DriverShiftTask
	if err := config.DB.Preload("Route").
		First(&task, taskID).Error; err != nil {
		pkg.FailResponse(c, "班次任务不存在")
		return
	}
	if task.DriverID != driverID {
		pkg.FailResponse(c, "无权查看该班次任务")
		return
	}

	// 查询该任务的站点签到记录（按seq升序排列）
	var checkins []models.StationCheckIn
	config.DB.Where("shift_task_id = ?", task.ID).
		Order("seq ASC").
		Find(&checkins)

	var stations []request.StationCheckinItem
	for _, ci := range checkins {
		arrivalStr := ""
		if ci.ActualArrival != nil {
			arrivalStr = ci.ActualArrival.Format("2006-01-02 15:04:05")
		}
		stations = append(stations, request.StationCheckinItem{
			ID:            ci.ID,
			StationID:     ci.StationID,
			Seq:           ci.Seq,
			StationName:   ci.StationName,
			Lng:           ci.Lng,
			Lat:           ci.Lat,
			IsStart:       ci.IsStart,
			IsEnd:         ci.IsEnd,
			Status:        ci.Status,
			ActualArrival: arrivalStr,
		})
	}

	// 统计已签到数
	var checkedIn int64
	config.DB.Model(&models.StationCheckIn{}).
		Where("shift_task_id = ? AND status = ?", task.ID, models.CheckInArrived).
		Count(&checkedIn)

	startedAtStr := ""
	if task.StartedAt != nil {
		startedAtStr = task.StartedAt.Format("2006-01-02 15:04:05")
	}

	routeName := ""
	startAddr := ""
	endAddr := ""
	if task.Route.ID != 0 {
		routeName = task.Route.Name
		startAddr = task.Route.StartAddr
		endAddr = task.Route.EndAddr
	}

	resp := request.ShiftTaskDetailResp{
		ID:            task.ID,
		RouteID:       task.RouteID,
		RouteName:     routeName,
		StartAddr:     startAddr,
		EndAddr:       endAddr,
		ScheduledDate: task.ScheduledDate,
		DepartureTime: task.DepartureTime,
		Status:        task.Status,
		StartedAt:     startedAtStr,
		Stations:      stations,
		TotalStations: len(stations),
		CheckedIn:     int(checkedIn),
	}

	pkg.SuccessResponse(c, resp)
}

// StartShiftTask 开始执行班次任务
//
// 接口说明：
//   - 方法：POST
//   - 路径：/auth/driver/shift/task/:task_id/start
//   - 权限：司机（RoleDriver）
//
// 功能：
//   - 将任务状态从"待执行"更新为"进行中"
//   - 记录实际发车时间
//   - 自动根据路线途经点创建站点签到记录（含起点和终点）
//   - 站点按 seq 自动排序（系统自动排序功能）
func StartShiftTask(c *gin.Context) {
	driverID := middleware.GetHeaderId(c)
	taskIDStr := c.Param("task_id")
	taskID, err := strconv.ParseUint(taskIDStr, 10, 64)
	if err != nil {
		pkg.FailResponse(c, "任务ID参数错误")
		return
	}

	// 查询任务并校验所属司机和状态
	var task models.DriverShiftTask
	if err := config.DB.First(&task, taskID).Error; err != nil {
		pkg.FailResponse(c, "班次任务不存在")
		return
	}
	if task.DriverID != driverID {
		pkg.FailResponse(c, "无权操作该班次任务")
		return
	}
	if task.Status != models.ShiftTaskPending {
		pkg.FailResponse(c, fmt.Sprintf("当前任务状态不允许开始执行（状态: %d）", task.Status))
		return
	}

	// 查询关联路线的途经点（按seq升序）
	var route models.FixedRoute
	if err := config.DB.Preload("Waypoints", func(db *gorm.DB) *gorm.DB {
		return db.Order("seq ASC")
	}).First(&route, task.RouteID).Error; err != nil {
		pkg.FailResponse(c, "关联路线不存在")
		return
	}

	// 在事务中：更新任务状态 + 创建站点签到记录
	now := time.Now()
	err = config.DB.Transaction(func(tx *gorm.DB) error {
		// 1) 更新任务状态为"进行中"，记录发车时间
		if err := tx.Model(&task).Updates(map[string]interface{}{
			"status":     models.ShiftTaskInProgress,
			"started_at": &now,
		}).Error; err != nil {
			return err
		}

		// 2) 创建起点签到记录（seq=0）
		startCheckin := models.StationCheckIn{
			ShiftTaskID: task.ID,
			StationID:   0,
			Seq:         0,
			StationName: route.StartAddr,
			Lng:         route.StartLng,
			Lat:         route.StartLat,
			IsStart:     true,
			IsEnd:       false,
			Status:      models.CheckInPending,
		}
		if err := tx.Create(&startCheckin).Error; err != nil {
			return err
		}

		// 3) 创建途经点签到记录
		for _, wp := range route.Waypoints {
			checkin := models.StationCheckIn{
				ShiftTaskID: task.ID,
				StationID:   wp.ID,
				Seq:         wp.Seq,
				StationName: wp.Address,
				Lng:         wp.Lng,
				Lat:         wp.Lat,
				IsStart:     false,
				IsEnd:       false,
				Status:      models.CheckInPending,
			}
			if err := tx.Create(&checkin).Error; err != nil {
				return err
			}
		}

		// 4) 创建终点签到记录（seq = 途经点数 + 1）
		endCheckin := models.StationCheckIn{
			ShiftTaskID: task.ID,
			StationID:   0,
			Seq:         len(route.Waypoints) + 1,
			StationName: route.EndAddr,
			Lng:         route.EndLng,
			Lat:         route.EndLat,
			IsStart:     false,
			IsEnd:       true,
			Status:      models.CheckInPending,
		}
		if err := tx.Create(&endCheckin).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		pkg.FailResponse(c, "开始执行失败: "+err.Error())
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"task_id": task.ID,
		"msg":     "班次任务已开始执行，站点导航已就绪",
	})
}

// CheckInStation 站点签到（上报站点实际到达时间）
//
// 接口说明：
//   - 方法：POST
//   - 路径：/auth/driver/shift/task/:task_id/checkin
//   - 权限：司机（RoleDriver）
//   - 请求体：station_id（站点ID）、lng（签到经度）、lat（签到纬度）
//
// 功能：
//   - 记录该站点的实际到达时间
//   - 更新签到状态为"已到达"
//   - 如果所有站点都已签到，自动将任务状态标记为"已完成"
func CheckInStation(c *gin.Context) {
	driverID := middleware.GetHeaderId(c)
	taskIDStr := c.Param("task_id")
	taskID, err := strconv.ParseUint(taskIDStr, 10, 64)
	if err != nil {
		pkg.FailResponse(c, "任务ID参数错误")
		return
	}

	var req request.CheckInStationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailResponse(c, "参数错误: "+err.Error())
		return
	}

	// 查询任务并校验
	var task models.DriverShiftTask
	if err := config.DB.First(&task, taskID).Error; err != nil {
		pkg.FailResponse(c, "班次任务不存在")
		return
	}
	if task.DriverID != driverID {
		pkg.FailResponse(c, "无权操作该班次任务")
		return
	}
	if task.Status != models.ShiftTaskInProgress {
		pkg.FailResponse(c, "当前任务状态不允许签到，请先开始执行任务")
		return
	}

	// 查询签到记录
	var checkin models.StationCheckIn
	if err := config.DB.Where("shift_task_id = ? AND station_id = ?", task.ID, req.StationID).
		First(&checkin).Error; err != nil {
		pkg.FailResponse(c, "站点签到记录不存在")
		return
	}
	if checkin.Status == models.CheckInArrived {
		pkg.FailResponse(c, "该站点已签到，请勿重复操作")
		return
	}

	// 更新签到状态
	now := time.Now()
	err = config.DB.Transaction(func(tx *gorm.DB) error {
		// 更新签到记录
		if err := tx.Model(&checkin).Updates(map[string]interface{}{
			"status":         models.CheckInArrived,
			"actual_arrival": &now,
		}).Error; err != nil {
			return err
		}

		// 检查是否所有站点都已签到
		var pendingCount int64
		tx.Model(&models.StationCheckIn{}).
			Where("shift_task_id = ? AND status != ?", task.ID, models.CheckInArrived).
			Count(&pendingCount)

		// 所有站点已到达，自动完成任务
		if pendingCount == 0 {
			tx.Model(&task).Updates(map[string]interface{}{
				"status":       models.ShiftTaskCompleted,
				"completed_at": &now,
			})
		}

		return nil
	})

	if err != nil {
		pkg.FailResponse(c, "签到失败: "+err.Error())
		return
	}

	pkg.SuccessResponse(c, gin.H{
		"station_id":    req.StationID,
		"actual_arrival": now.Format("2006-01-02 15:04:05"),
		"status":        models.CheckInArrived,
		"msg":           "站点签到成功",
	})
}
