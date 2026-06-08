// ============================================================
// 【文件说明】紧急标准验证 — 业务逻辑层
// 接口名称：verify_emergency_standards
// 核心功能：
//   1. 极端天气下强制核验车辆驱动类型（必须四驱）
//   2. 验证司机驾龄是否超过5年
//   3. 验证应急物资是否已储备
//   4. 三项全部通过才允许接单
// ============================================================

package service

import (
	"context"
	"fmt"
	"log"
	"taxi25k/common/config"
	"taxi25k/common/models"
	"taxi25k/common/pkg"
	"time"
)

// ==================== 结构体定义 ====================

// EmergencyVerifyService 紧急验证服务
type EmergencyVerifyService struct {
	pkg.UnimplementedEmergencyVerifyServer
}

// ==================== 核心 RPC 方法 ====================

// VerifyEmergencyStandards 紧急标准验证（主方法）
// 业务流程：
//   Step 1: 参数校验
//   Step 2: 查询司机信息（获取驾龄、车辆信息）
//   Step 3: 验证项1 — 车辆驱动类型检测（暴雨红色预警必须四驱）
//   Step 4: 验证项2 — 驾龄检测（必须≥5年）
//   Step 5: 验证项3 — 应急物资检测（必须已储备）
//   Step 6: 综合判定 — 全部通过才允许接单
//   Step 7: 记录验证日志并返回结果
func (s *EmergencyVerifyService) VerifyEmergencyStandards(ctx context.Context, req *pkg.EmergencyVerifyReq) (*pkg.EmergencyVerifyResp, error) {
	// --- Step 1: 参数校验 ---
	if req.DriverId <= 0 {
		return &pkg.EmergencyVerifyResp{Code: 400, Msg: "驾驶员ID不合法"}, nil
	}
	if req.City == "" {
		return &pkg.EmergencyVerifyResp{Code: 400, Msg: "城市名称不能为空"}, nil
	}
	if req.WeatherAlertLevel == "" {
		return &pkg.EmergencyVerifyResp{Code: 400, Msg: "天气预警等级不能为空"}, nil
	}
	if req.VehicleDriveType == "" {
		return &pkg.EmergencyVerifyResp{Code: 400, Msg: "车辆驱动类型不能为空"}, nil
	}

	// --- Step 2: 查询司机信息 ---
	var driverModel models.Driver
	if err := config.DB.First(&driverModel, req.DriverId).Error; err != nil {
		return &pkg.EmergencyVerifyResp{Code: 500, Msg: "司机不存在"}, nil
	}

	// 司机状态必须是正常才能进行紧急验证
	if driverModel.Status != 2 { // 2=正常（已审核通过）
		return &pkg.EmergencyVerifyResp{
			Code: 400,
			Msg:  fmt.Sprintf("司机当前状态异常（状态码：%d），无法进行紧急验证", driverModel.Status),
		}, nil
	}

	// 查询司机车辆信息
	var carModel models.Car
	carInfoAvailable := true
	if driverModel.CarId > 0 {
		if err := config.DB.First(&carModel, driverModel.CarId).Error; err != nil {
			carInfoAvailable = false
			log.Printf("[紧急验证] 司机%d车辆信息查询失败: %v", driverModel.ID, err)
		}
	}

	// 计算司机驾龄
	drivingYears := calculateDrivingYears(driverModel.DriverLicense)

	// --- Step 3~5: 逐项验证 ---
	var passed []string
	var failed []string

	// ============ 验证项1：车辆四驱检测 ============
	isRedAlert := req.WeatherAlertLevel == "red"
	is4WD := detect4WD(req.VehicleDriveType, carModel, carInfoAvailable)

	if isRedAlert {
		// 红色预警：强制四驱
		if is4WD {
			passed = append(passed, fmt.Sprintf("车辆四驱验证通过（驱动类型：%s），满足暴雨红色预警强制要求", req.VehicleDriveType))
		} else {
			failed = append(failed, fmt.Sprintf("车辆四驱验证未通过（驱动类型：%s），暴雨红色预警强制要求四驱车辆方可接单", req.VehicleDriveType))
		}
	} else {
		// 橙色/黄色预警：建议四驱但不强制
		if is4WD {
			passed = append(passed, fmt.Sprintf("车辆四驱验证通过（驱动类型：%s），适合当前天气条件", req.VehicleDriveType))
		} else {
			passed = append(passed, fmt.Sprintf("车辆驱动类型为%s，当前非红色预警，可正常接单（建议四驱）", req.VehicleDriveType))
		}
	}

	// ============ 验证项2：驾龄检测 ============
	const minDrivingYears = 5
	if drivingYears >= minDrivingYears {
		passed = append(passed, fmt.Sprintf("驾龄验证通过（驾龄：%d年），满足极端天气%d年以上要求", drivingYears, minDrivingYears))
	} else {
		failed = append(failed, fmt.Sprintf("驾龄验证未通过（驾龄：%d年），极端天气要求驾龄≥%d年方可接单", drivingYears, minDrivingYears))
	}

	// ============ 验证项3：应急物资检测 ============
	if req.EmergencySuppliesReady {
		passed = append(passed, "应急物资验证通过（雨伞、反光背心、急救包等已储备）")
	} else {
		failed = append(failed, "应急物资验证未通过（需携带雨伞、反光背心、急救包、三角警示牌等）")
	}

	// --- Step 6: 综合判定 ---
	canAccept := len(failed) == 0

	var reason string
	if canAccept {
		reason = fmt.Sprintf("全部紧急标准验证通过（%d项），允许在%s天气下接单运营", len(passed), weatherAlertLabel(req.WeatherAlertLevel))
	} else {
		reason = fmt.Sprintf("共有%d项验证未通过，禁止在当前%s天气下接单：", len(failed), weatherAlertLabel(req.WeatherAlertLevel))
		for _, f := range failed {
			reason += "\n  ❌ " + f
		}
	}

	weatherTips := generateWeatherTips(req.WeatherAlertLevel, canAccept, driverModel.Name)

	// --- Step 7: 日志记录 ---
	log.Printf("[紧急验证] driverId=%d city=%s weather=%s drivingYears=%d is4WD=%v supplies=%v result=%v",
		req.DriverId, req.City, req.WeatherAlertLevel, drivingYears, is4WD, req.EmergencySuppliesReady, canAccept)

	return &pkg.EmergencyVerifyResp{
		Code:               200,
		Msg:                "紧急标准验证完成",
		CanAcceptOrders:    canAccept,
		Reason:             reason,
		RequirementsPassed: passed,
		RequirementsFailed: failed,
		DrivingYears:       int32(drivingYears),
		VehicleDriveType:   req.VehicleDriveType,
		WeatherTips:        weatherTips,
	}, nil
}

// ==================== 辅助函数 ====================

// calculateDrivingYears 根据驾驶证号（初次领证日期）计算驾龄
// driverLicense 格式: "2006-01-02" 表示初次领证日期
func calculateDrivingYears(driverLicense string) int {
	issueDate, err := time.Parse("2006-01-02", driverLicense)
	if err != nil {
		// 解析失败时返回默认最低驾龄
		return 1
	}
	years := time.Now().Year() - issueDate.Year()
	if time.Now().Before(issueDate.AddDate(years, 0, 0)) {
		years--
	}
	if years < 0 {
		years = 0
	}
	return years
}

// detect4WD 检测车辆是否为四驱
func detect4WD(driveType string, car models.Car, carInfoAvailable bool) bool {
	if driveType == "4WD" {
		return true
	}
	if carInfoAvailable {
		awdModels := []string{
			"汉兰达", "普拉多", "兰德酷路泽", "帕杰罗",
			"途观L", "途昂", "探险者", "大切诺基",
			"路虎", "牧马人", "奔驰G", "宝马X5", "宝马X7",
			"奥迪Q7", "沃尔沃XC90", "领航员",
		}
		for _, m := range awdModels {
			if contains(car.CarModel, m) {
				return true
			}
		}
	}
	return false
}

// contains 简单的字符串包含判断
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// weatherAlertLabel 天气预警等级的中文标签
func weatherAlertLabel(level string) string {
	labels := map[string]string{
		"red":    "暴雨红色预警",
		"orange": "暴雨橙色预警",
		"yellow": "暴雨黄色预警",
	}
	if label, ok := labels[level]; ok {
		return label
	}
	return level + "预警"
}

// generateWeatherTips 生成天气安全建议
func generateWeatherTips(alertLevel string, canAccept bool, driverName string) string {
	var title string
	if driverName != "" {
		title = fmt.Sprintf("【%s师傅】", driverName)
	} else {
		title = "【司机】"
	}

	if canAccept {
		switch alertLevel {
		case "red":
			return title + "暴雨红色预警中，请务必减速慢行，开启双闪灯，注意避开积水路段。如遇极端情况请立即靠边停车并联系平台。"
		case "orange":
			return title + "橙色预警，路面湿滑，请保持安全车距，注意观察路况。建议携带雨具接驾乘客。"
		case "yellow":
			return title + "黄色预警，注意行车安全，减速慢行即可正常运营。"
		default:
			return title + "当前天气特殊，请注意行车安全。"
		}
	} else {
		switch alertLevel {
		case "red":
			return "暴雨红色预警期间，不满足紧急运营标准的司机禁止接单。请待天气好转或满足全部要求后重新验证。"
		case "orange":
			return "橙色预警，请尽快补充应急物资或升级车辆以满足验证要求。"
		default:
			return "请完善车辆信息和应急物资后重新验证。"
		}
	}
}
