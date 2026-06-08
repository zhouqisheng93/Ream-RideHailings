package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"taxi25k/common/bao"              //常量定义包
	"taxi25k/common/config"           //项目配置包
	"taxi25k/common/models"           //数据模型包
	"taxi25k/common/pkg"              //封装工具包
	pbd "taxi25k/common/proto/driver" //proto包
	"time"                            //时间处理包

	"gorm.io/gorm"
)

// --- Sentinel errors ---
var (
	ErrPhoneRegistered     = errors.New("手机号已注册为司机")
	ErrIDCardRegistered    = errors.New("身份证已注册为司机")
	ErrLicenseDateFormat   = errors.New("驾照初次领证日期格式错误，正确格式为：2006-01-02")
	ErrBirthdayParseFailed = errors.New("身份证出生日期解析失败")
	ErrInvalidDriverID     = errors.New("无效的司机ID")
	ErrInvalidAuditStatus  = errors.New("无效的审核状态")
	ErrBeginTxFailed       = errors.New("开启事务失败")
	ErrQueryDriverFailed   = errors.New("查询司机信息失败")
	ErrDriverNotFound      = errors.New("司机不存在")
	ErrUpdateStatusFailed  = errors.New("更新司机状态失败")
	ErrTxCommitFailed      = errors.New("提交事务失败")
	ErrInvalidLngLat       = errors.New("无效的经纬度参数")
	ErrQueryDriver         = errors.New("该司机查询失败")
	ErrDriverNotExist      = errors.New("该司机不存在")
	ErrOrderGrabbed        = errors.New("订单已被其他司机抢走")
	ErrDriverNotOnline     = errors.New("司机当前状态必须正常+当前在线才允许接单")
	ErrOrderQueryFailed    = errors.New("订单查询失败")
	ErrOrderTaken          = errors.New("订单已被其他司机接走")
	ErrOrderUpdateFailed   = errors.New("订单状态修改失败")
	ErrDriverUpdateFailed  = errors.New("司机状态以及位置更新失败")
	ErrInvalidOrderID      = errors.New("订单ID不合法")
	ErrInvalidDriverParam  = errors.New("司机ID不合法")
	ErrInvalidEndCoord     = errors.New("结束经纬度不合法")
	ErrInvalidTripParam    = errors.New("行程里程或时长不合法")
	ErrDriverNotOnTrip     = errors.New("司机当前状态必须正常+接单中才允许完成行程")
	ErrOrderTxFailed       = errors.New("订单事务开启失败")
	ErrOrderMismatch       = errors.New("司机与订单不匹配")
	ErrSettleFailed        = errors.New("订单结算事务提交失败")
	ErrDriverStateAbnormal = errors.New("司机当前状态异常")
	ErrStatusUpdateFailed  = errors.New("司机状态更新失败")
	ErrCancelFailed        = errors.New("订单取消事务提交失败")
)

// 定义空接口
type Service struct {
	pbd.UnimplementedDriverServer
}

// DriverAdd 司机注册业务
// Author syy
// Time 2026-05-25
// Tags DriverAdd
// @summary 司机注册（含手机号/身份证去重校验、驾龄判断、年龄判断）
// @parameter 司机注册请求参数（包含用户ID、姓名、手机号、身份证、驾照信息、车辆信息）
// @produce 司机注册响应（注册结果、司机ID）
// @return error 业务错误信息（手机号已注册/身份证已注册/驾龄不足/年龄不足/注册失败）
func (s *Service) DriverAdd(ctx context.Context, req *pbd.DriverAddReq) (*pbd.DriverAddResp, error) {
	var count int64
	config.DB.Model(&models.Driver{}).Where("phone = ?", req.Phone).Count(&count)
	if count > 0 {
		return nil, ErrPhoneRegistered
	}
	config.DB.Model(&models.Driver{}).Where("id_card = ?", req.IdCard).Count(&count)
	if count > 0 {
		return nil, ErrIDCardRegistered
	}

	//  驾龄校验（示例：必须驾龄≥3年，可根据业务调整）
	// 假设 req.DriverLicenseIssueDate 为驾照初次领证日期（格式如：2006-01-02）
	issueDate, err := time.Parse("2006-01-02", req.DriverLicense)
	if err != nil {
		return nil, ErrLicenseDateFormat
	}
	// 计算驾龄（当前年份 - 领证年份）
	now := time.Now()
	driverAge := now.Year() - issueDate.Year()
	// 如果当前日期还没到今年的领证日期，驾龄要减1
	if now.Before(issueDate.AddDate(driverAge, 0, 0)) {
		driverAge--
	}
	// 业务规则：驾龄不足3年，不允许注册
	if driverAge < 3 {
		return nil, fmt.Errorf("驾龄不足，当前驾龄%d年，要求至少3年", driverAge)
	}
	birthdayStr, err := pkg.GetBirthdayFromIdCard(req.IdCard) //GetBirthdayFromIdCard-封装从18位身份证号提取出生日期
	if err != nil {
		return nil, err
	}
	birthday, err := time.Parse("2006-01-02", birthdayStr)
	if err != nil {
		return nil, ErrBirthdayParseFailed
	}
	age := now.Year() - birthday.Year()
	if now.Before(birthday.AddDate(age, 0, 0)) {
		age--
	}
	if age < bao.DriverMinAge {
		return nil, fmt.Errorf("司机年龄不足%d周岁，当前年龄%d岁，不允许注册", bao.DriverMinAge, age)
	}
	// 2. 组装司机数据（和你结构体字段一一对应）
	driver := &models.Driver{
		UserId:        int(req.UserId),
		Name:          req.Name,
		Phone:         req.Phone,
		IdCard:        req.IdCard,
		DriverLicense: req.DriverLicense,
		CarId:         int(req.CarId),
		CarNo:         req.CarNo,
		CarType:       int(req.CarType),
		Score:         5.0, // 新司机默认5分
		Status:        1,   // 状态 1-待审核
		OnlineStatus:  1,   // 在线状态 1-离线
		CurrentLng:    0.0, // 初始无位置
		CurrentLat:    0.0,
	}

	// 3. 插入数据库
	if err := config.DB.Create(driver).Error; err != nil {
		return nil, fmt.Errorf("司机注册失败: %w", err)
	}

	// 4. 返回成功
	return &pbd.DriverAddResp{
		Code:     0,
		Msg:      "司机注册成功，等待审核",
		DriverId: int64(driver.ID),
	}, nil
}

// DriverAudit 司机审核业务
// Tags DriverAudit
// @summary 审核司机注册申请（更新司机审核状态）
// @parameter 司机审核请求参数（包含司机ID、审核状态）
// @produce 司机审核响应（审核结果）
// @return error 业务错误信息（无效的司机ID/无效的审核状态/查询司机信息失败/司机不存在/更新司机状态失败/事务失败）
func (s *Service) DriverAudit(ctx context.Context, req *pbd.DriverAuditRequest) (*pbd.CommonResponse, error) {
	if req.DriverId <= 0 {
		return nil, ErrInvalidDriverID
	}
	if req.Status <= 0 {
		return nil, ErrInvalidAuditStatus
	}

	var driverModel models.Driver

	// 2. 开启数据库事务，保证查询+更新的原子性
	tx := config.DB.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("开启事务失败: %w", tx.Error)
	}
	// 事务异常时自动回滚
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 3. 校验司机是否存在
	err := driverModel.FindById(tx, req.DriverId)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("查询司机信息失败: %w", err)
	}
	if driverModel.ID == 0 {
		tx.Rollback()
		return nil, ErrDriverNotFound
	}

	// 4. 更新司机审核状态
	driverModel.Status = int(req.Status)
	err = driverModel.UpdatedData(tx)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("更新司机状态失败: %w", err)
	}

	// 5. 提交事务
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("提交事务失败: %w", err)
	}

	//  返回成功
	return &pbd.CommonResponse{
		Code: 0,
		Msg:  "司机审核成功",
	}, nil
}

// DriverUpdateLocation 司机更新位置业务
// Tags DriverUpdateLocation
// @summary 更新司机实时位置（经纬度校验、事务更新）
// @parameter 司机更新位置请求参数（包含司机ID、当前纬度、当前经度）
// @produce 司机更新位置响应（更新结果）
// @return error 业务错误信息（无效的司机ID/无效的经纬度参数/司机不存在/更新位置失败/事务失败）
func (s *Service) DriverUpdateLocation(ctx context.Context, req *pbd.DriverUpdateLocationRequest) (*pbd.CommonResponse, error) {
	// 1. 前置参数校验（快速失败，避免无效DB操作）
	if req.DriverId <= 0 {
		return nil, ErrInvalidDriverID
	}
	// 经纬度合法性校验（纬度：-90~90，经度：-180~180）
	if req.CurrentLat < -90 || req.CurrentLat > 90 || req.CurrentLng < -180 || req.CurrentLng > 180 {
		return nil, ErrInvalidLngLat
	}
	// 2. 开启数据库事务（保证查询+更新原子性）
	tx := config.DB.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("开启事务失败: %w", tx.Error)
	}
	// 异常panic时自动回滚
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	// 3. 校验司机是否存在（使用事务执行）
	var driverModel models.Driver
	err := driverModel.FindById(tx, req.DriverId)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("查询司机信息失败: %w", err)
	}
	if driverModel.ID == 0 {
		tx.Rollback()
		return nil, ErrDriverNotFound
	}
	// 4. 增量更新位置（仅更新经纬度字段，减少锁竞争和数据写入量）
	now := time.Now()
	err = tx.Model(&driverModel).
		Where("id = ?", req.DriverId).
		Updates(map[string]interface{}{
			"current_lat": req.CurrentLat,
			"current_lng": req.CurrentLng,
			"updated_at":  now,
		}).Error
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("更新司机位置失败: %w", err)
	}
	// 5. 提交事务
	if err = tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("提交事务失败: %w", err)
	}

	return &pbd.CommonResponse{
		Code: 0,
		Msg:  "司机位置更新成功",
	}, nil
}

// DriverList 司机列表查询业务
// Tags DriverList
// @summary 分页查询司机列表（含搜索条件过滤）
// @parameter 司机列表请求参数（包含分页参数、筛选条件）
// @produce 司机列表响应（司机信息列表、总记录数）
// @return error 业务错误信息（查询失败）
func (s *Service) DriverList(ctx context.Context, req *pbd.DriverListRequest) (*pbd.DriverListResponse, error) {
	var DriverModel models.Driver
	var list []models.Driver
	var total int64
	list, total = DriverModel.FindByList(config.DB, req)

	// 4. 组装返回数据
	respList := make([]*pbd.DriverInfo, 0, len(list))
	for _, driver := range list {
		respList = append(respList, &pbd.DriverInfo{
			Id:         int32(driver.ID),
			UserId:     int32(driver.UserId),
			Name:       driver.Name,
			Phone:      driver.Phone,
			CarNo:      driver.CarNo,
			Status:     int32(driver.Status),
			CurrentLng: driver.CurrentLng,
			CurrentLat: driver.CurrentLat,
			CreatedAt:  driver.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	// 5. 返回成功
	return &pbd.DriverListResponse{
		Code:  0,
		Msg:   "查询成功",
		List:  respList,
		Total: total,
	}, nil
}

// DriverAcceptsOrder 司机接单
func (s *Service) DriverAcceptsOrder(ctx context.Context, req *pbd.DriverAcceptsOrderReq) (*pbd.DriverAcceptsOrderResp, error) {

	//查询司机是否存在
	var DriverModel models.Driver
	err := DriverModel.FindDriverByID(config.DB, req.DriverId)
	if err != nil {
		return nil, ErrQueryDriver
	}

	if DriverModel.ID == 0 {
		return nil, ErrDriverNotExist
	}
	//加redis分布式锁
	lock := fmt.Sprintf("%d:%d", req.OrderId, req.DriverId)
	locked, err := config.RDB.SetNX(config.Ctx, lock, 1, 5*time.Second).Result()
	if err != nil || !locked {
		return nil, ErrOrderGrabbed
	}

	defer config.RDB.Del(config.Ctx, lock)

	if DriverModel.Status != 2 || DriverModel.OnlineStatus != 2 {
		return nil, ErrDriverNotOnline
	}

	var OrderModel models.Order
	err = OrderModel.FindDateByOrderNo(config.DB, req.OrderId)
	if err != nil {
		return nil, ErrOrderQueryFailed
	}

	if OrderModel.OrderStatus != 1 {
		return nil, ErrOrderTaken
	}

	tx := config.DB.Begin()

	OrderModel.OrderStatus = 2
	err = OrderModel.UpdateOrderStatus(tx)
	if err != nil {
		tx.Rollback()
		return nil, ErrOrderUpdateFailed
	}

	DriverModel.CurrentLng = req.CurrentLng
	DriverModel.CurrentLat = req.CurrentLat
	DriverModel.Status = 3

	err = DriverModel.UpdateDriverStatus(tx)
	if err != nil {
		tx.Rollback()
		return nil, ErrDriverUpdateFailed
	}
	tx.Commit()

	return &pbd.DriverAcceptsOrderResp{
		Code:            200,
		Message:         "司机接单成功",
		OrderId:         req.OrderId,
		DriverId:        req.DriverId,
		NewOnlineStatus: int32(DriverModel.OnlineStatus),
	}, nil
}
func validLngLat(lng, lat float64) bool { //经纬度合法性校验
	return lng >= -180 && lng <= 180 && lat >= -90 && lat <= 90
}

// DriverCompleteTrip 司机完成行程并触发订单结算
func (s *Service) DriverCompleteTrip(ctx context.Context, req *pbd.DriverCompleteTripReq) (*pbd.DriverCompleteTripResp, error) {
	if req.OrderId <= 0 {
		return nil, ErrInvalidOrderID
	}
	if req.DriverId <= 0 {
		return nil, ErrInvalidDriverParam
	}

	if !validLngLat(req.EndLng, req.EndLat) {
		return nil, ErrInvalidEndCoord
	}
	if req.Distance <= 0 || req.Duration <= 0 {
		return nil, ErrInvalidTripParam
	}

	var DriverModel models.Driver
	err := DriverModel.FindDriverByID(config.DB, req.DriverId)
	if err != nil {
		return nil, ErrQueryDriver
	}
	if DriverModel.ID == 0 {
		return nil, ErrDriverNotExist
	}
	if DriverModel.Status != 2 || DriverModel.OnlineStatus != 3 {
		return nil, ErrDriverNotOnTrip
	}

	tx := config.DB.Begin()
	if tx.Error != nil {
		return nil, ErrOrderTxFailed
	}

	var OrderModel models.Order
	if err = OrderModel.FindByIDForUpdate(tx, req.OrderId); err != nil {
		tx.Rollback()
		return nil, ErrOrderQueryFailed
	}
	if OrderModel.DriverId != int(req.DriverId) {
		tx.Rollback()
		return nil, ErrOrderMismatch
	}

	actualPrice, err := OrderModel.FinishTrip(tx, req.EndLng, req.EndLat, int(req.Distance), int(req.Duration))
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	DriverModel.CurrentLng = req.EndLng
	DriverModel.CurrentLat = req.EndLat
	DriverModel.OnlineStatus = 2
	if err = DriverModel.UpdateDriverStatus(tx); err != nil {
		tx.Rollback()
		return nil, ErrDriverUpdateFailed
	}
	if err := tx.Commit().Error; err != nil {
		return nil, ErrSettleFailed
	}

	return &pbd.DriverCompleteTripResp{
		Code:            200,
		Message:         "行程完成，订单结算成功",
		OrderId:         req.OrderId,
		DriverId:        req.DriverId,
		OrderStatus:     int32(OrderModel.OrderStatus),
		PayStatus:       int32(OrderModel.PayStatus),
		ActualPrice:     float32(actualPrice),
		NewOnlineStatus: int32(DriverModel.OnlineStatus),
	}, nil
}

// DriverCancelOrder 司机取消未完成订单
func (s *Service) DriverCancelOrder(ctx context.Context, req *pbd.DriverCancelOrderReq) (*pbd.DriverCancelOrderResp, error) {
	if req.OrderId <= 0 {
		return nil, ErrInvalidOrderID
	}
	if req.DriverId <= 0 {
		return nil, ErrInvalidDriverParam
	}

	var DriverModel models.Driver
	err := DriverModel.FindDriverByID(config.DB, req.DriverId)
	if err != nil {
		return nil, ErrQueryDriver
	}
	if DriverModel.ID == 0 {
		return nil, ErrDriverNotExist
	}
	if DriverModel.Status != 2 {
		return nil, ErrDriverStateAbnormal
	}

	tx := config.DB.Begin()
	if tx.Error != nil {
		return nil, ErrOrderTxFailed
	}

	var OrderModel models.Order
	if err = OrderModel.FindByIDForUpdate(tx, req.OrderId); err != nil {
		tx.Rollback()
		return nil, ErrOrderQueryFailed
	}
	if OrderModel.DriverId != int(req.DriverId) {
		tx.Rollback()
		return nil, ErrOrderMismatch
	}
	if err = OrderModel.Cancel(tx); err != nil {
		tx.Rollback()
		return nil, err
	}

	DriverModel.OnlineStatus = 2
	if err = DriverModel.UpdateDriverStatus(tx); err != nil {
		tx.Rollback()
		return nil, ErrStatusUpdateFailed
	}
	if err := tx.Commit().Error; err != nil {
		return nil, ErrCancelFailed
	}

	return &pbd.DriverCancelOrderResp{
		Code:            200,
		Message:         "订单取消成功",
		OrderId:         req.OrderId,
		DriverId:        req.DriverId,
		OrderStatus:     int32(OrderModel.OrderStatus),
		PayStatus:       int32(OrderModel.PayStatus),
		NewOnlineStatus: int32(DriverModel.OnlineStatus),
	}, nil
}

// CarRegister 车辆信息备案
// yxy 6-1
// 接收司机提交的品牌、型号、颜色、车牌号及车辆外观照片URL
func (s *Service) CarRegister(ctx context.Context, req *pbd.CarRegisterReq) (*pbd.CarRegisterResp, error) {
	if req.DriverId <= 0 {
		return &pbd.CarRegisterResp{Code: 500, Msg: "司机ID不能为空"}, nil
	}
	if req.PlateNo == "" {
		return &pbd.CarRegisterResp{Code: 500, Msg: "车牌号不能为空"}, nil
	}
	if req.CarBrand == "" {
		return &pbd.CarRegisterResp{Code: 500, Msg: "车辆品牌不能为空"}, nil
	}
	if req.CarModel == "" {
		return &pbd.CarRegisterResp{Code: 500, Msg: "车辆型号不能为空"}, nil
	}

	// 检查司机是否存在
	var driver models.Driver
	if err := config.DB.First(&driver, req.DriverId).Error; err != nil {
		return &pbd.CarRegisterResp{Code: 500, Msg: "司机不存在"}, nil
	}

	// 构建车辆信息
	car := models.Car{
		DriverId: int(req.DriverId),
		PlateNo:  req.PlateNo,
		CarBrand: req.CarBrand,
		CarModel: req.CarModel,
		CarColor: req.CarColor,
		CarYear:  int(req.CarYear),
		SeatNum:  int(req.SeatNum),
		CarType:  int(req.CarType),
		CarImg:   req.CarImgUrl,
		Status:   1, // 默认待审核
	}

	// 开启事务：保存车辆信息并更新司机关联
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&car).Error; err != nil {
			return fmt.Errorf("车辆信息保存失败: %w", err)
		}
		// 更新司机表的车辆关联信息
		updates := map[string]interface{}{
			"car_id":   car.ID,
			"car_no":   req.PlateNo,
			"car_type": req.CarType,
		}
		if err := tx.Model(&models.Driver{}).Where("id = ?", req.DriverId).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新司机关联信息失败: %w", err)
		}
		return nil
	})

	if err != nil {
		return &pbd.CarRegisterResp{Code: 500, Msg: err.Error()}, nil
	}

	return &pbd.CarRegisterResp{
		Code:  200,
		Msg:   "车辆信息备案成功，待审核",
		CarId: int64(car.ID),
	}, nil
}

// 合规审核需要的基础证件类型列表
var requiredDocTypes = []string{
	models.DocTypeDriverLicense,
	models.DocTypeVehicleLicense,
	models.DocTypeIDCardFront,
	models.DocTypeIDCardBack,
}

// ComplianceAudit 统一合规审核
// 状态流转图：
//   待审(1) --提交审核(1)--> 待审(1) [校验材料完整性]
//   待审(1) --审核通过(2)--> 正常(2) [同时自动通过车辆和证件]
//   待审(1) --审核驳回(3)--> 待审(1) [记录驳回原因，驳回车辆和证件]
func (s *Service) ComplianceAudit(ctx context.Context, req *pbd.ComplianceAuditReq) (*pbd.ComplianceAuditResp, error) {
	// 1. 参数校验
	if req.DriverId <= 0 {
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "司机ID不能为空"}, nil
	}
	if req.AuditAction < bao.AuditActionSubmit || req.AuditAction > bao.AuditActionReject {
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "无效的审核动作（1-提交 2-通过 3-驳回）"}, nil
	}
	if req.AuditAction == bao.AuditActionReject && req.RejectReason == "" {
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "审核驳回时必须填写驳回原因"}, nil
	}

	// 2. 查询司机是否存在
	var driverModel models.Driver
	if err := config.DB.First(&driverModel, req.DriverId).Error; err != nil {
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "司机不存在"}, nil
	}

	// 3. 校验司机状态：只有待审状态才能进行合规审核操作
	if driverModel.Status != bao.DriverStatusPending {
		return &pbd.ComplianceAuditResp{
			Code:         500,
			Msg:          fmt.Sprintf("司机当前状态不允许操作，当前状态: %d (仅待审状态可操作)", driverModel.Status),
			DriverStatus: int32(driverModel.Status),
		}, nil
	}

	// 4. 根据审核动作执行状态流转
	switch req.AuditAction {
	case bao.AuditActionSubmit:
		return s.handleComplianceSubmit(driverModel, req)
	case bao.AuditActionPass:
		return s.handleCompliancePass(driverModel, req)
	case bao.AuditActionReject:
		return s.handleComplianceReject(driverModel, req)
	default:
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "未知的审核动作"}, nil
	}
}

// handleComplianceSubmit 提交审核：校验材料并标记提交
func (s *Service) handleComplianceSubmit(driver models.Driver, req *pbd.ComplianceAuditReq) (*pbd.ComplianceAuditResp, error) {
	// 查询司机上传的证件情况
	var docCount int64
	config.DB.Model(&models.DriverDocument{}).Where("driver_id = ?", driver.ID).Count(&docCount)
	if docCount == 0 {
		return &pbd.ComplianceAuditResp{
			Code: 500,
			Msg:  "请先上传基础证件（驾驶证、行驶证、身份证正反面）",
		}, nil
	}

	// 查询每种必传证件是否都已至少有一份
	var existingTypes []string
	config.DB.Model(&models.DriverDocument{}).
		Where("driver_id = ?", driver.ID).
		Where("doc_type IN ?", requiredDocTypes).
		Select("DISTINCT doc_type").
		Find(&existingTypes)

	missingTypes := make([]string, 0)
	for _, t := range requiredDocTypes {
		found := false
		for _, et := range existingTypes {
			if et == t {
				found = true
				break
			}
		}
		if !found {
			missingTypes = append(missingTypes, t)
		}
	}
	if len(missingTypes) > 0 {
		missingNames := make([]string, 0, len(missingTypes))
		for _, t := range missingTypes {
			name := docTypeToName(t)
			missingNames = append(missingNames, name)
		}
		return &pbd.ComplianceAuditResp{
			Code: 500,
			Msg:  fmt.Sprintf("缺少必要证件: %s", strings.Join(missingNames, "、")),
		}, nil
	}

	// 更新司机提交时间
	tx := config.DB.Begin()
	if tx.Error != nil {
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "开启事务失败"}, nil
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 清除旧驳回原因
	if err := tx.Model(&driver).Where("id = ?", driver.ID).
		Update("reject_reason", "").Error; err != nil {
		tx.Rollback()
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "更新失败"}, nil
	}

	if err := tx.Commit().Error; err != nil {
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "提交事务失败"}, nil
	}

	// 统计证件事项
	approved, total := s.countDocuments(driver.ID)

	return &pbd.ComplianceAuditResp{
		Code:             200,
		Msg:              "合规材料已提交，等待审核",
		DriverStatus:     bao.DriverStatusPending,
		CarStatus:        0,
		DocumentApproved: int32(approved),
		DocumentTotal:    int32(total),
	}, nil
}

// handleCompliancePass 审核通过：司机状态→正常，车辆→通过，证件→通过
func (s *Service) handleCompliancePass(driver models.Driver, req *pbd.ComplianceAuditReq) (*pbd.ComplianceAuditResp, error) {
	tx := config.DB.Begin()
	if tx.Error != nil {
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "开启事务失败"}, nil
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	now := time.Now()
	// 5.1 更新司机状态为正常（审核通过）
	if err := tx.Model(&models.Driver{}).Where("id = ?", driver.ID).
		Updates(map[string]interface{}{
			"status":        bao.DriverStatusApproved,
			"reject_reason": "",
			"updated_at":    now,
		}).Error; err != nil {
		tx.Rollback()
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "更新司机状态失败"}, nil
	}

	// 5.2 更新车辆状态为通过（如果有且为待审核状态）
	if driver.CarId > 0 {
		if err := tx.Model(&models.Car{}).Where("id = ? AND status = ?", driver.CarId, bao.CarStatusPending).
			Update("status", bao.CarStatusApproved).Error; err != nil {
			tx.Rollback()
			return &pbd.ComplianceAuditResp{Code: 500, Msg: "更新车辆状态失败"}, nil
		}
	}

	// 5.3 更新所有待审核证件为通过
	if err := tx.Model(&models.DriverDocument{}).
		Where("driver_id = ? AND status = ?", driver.ID, models.DocStatusPending).
		Updates(map[string]interface{}{
			"status":     models.DocStatusApproved,
			"updated_at": now,
		}).Error; err != nil {
		tx.Rollback()
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "更新证件状态失败"}, nil
	}

	if err := tx.Commit().Error; err != nil {
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "提交事务失败"}, nil
	}

	// 查询最终车辆状态
	carStatus := int32(0)
	if driver.CarId > 0 {
		var car models.Car
		config.DB.First(&car, driver.CarId)
		carStatus = int32(car.Status)
	}

	approved, total := s.countDocuments(driver.ID)

	return &pbd.ComplianceAuditResp{
		Code:             200,
		Msg:              "合规审核通过，司机状态已更新为正常",
		DriverStatus:     bao.DriverStatusApproved,
		CarStatus:        carStatus,
		DocumentApproved: int32(approved),
		DocumentTotal:    int32(total),
	}, nil
}

// handleComplianceReject 审核驳回：记录驳回原因，驳回车辆和证件
func (s *Service) handleComplianceReject(driver models.Driver, req *pbd.ComplianceAuditReq) (*pbd.ComplianceAuditResp, error) {
	tx := config.DB.Begin()
	if tx.Error != nil {
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "开启事务失败"}, nil
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	now := time.Now()
	// 6.1 更新司机驳回原因（状态保持待审，可重新提交）
	if err := tx.Model(&models.Driver{}).Where("id = ?", driver.ID).
		Updates(map[string]interface{}{
			"reject_reason": req.RejectReason,
			"updated_at":    now,
		}).Error; err != nil {
		tx.Rollback()
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "更新驳回原因失败"}, nil
	}

	// 6.2 驳回待审核的车辆
	if driver.CarId > 0 {
		if err := tx.Model(&models.Car{}).Where("id = ? AND status = ?", driver.CarId, bao.CarStatusPending).
			Updates(map[string]interface{}{
				"status": bao.CarStatusRejected,
			}).Error; err != nil {
			tx.Rollback()
			return &pbd.ComplianceAuditResp{Code: 500, Msg: "更新车辆状态失败"}, nil
		}
	}

	// 6.3 驳回所有待审核证件
	if err := tx.Model(&models.DriverDocument{}).
		Where("driver_id = ? AND status = ?", driver.ID, models.DocStatusPending).
		Updates(map[string]interface{}{
			"status":        models.DocStatusRejected,
			"reject_reason": req.RejectReason,
			"updated_at":    now,
		}).Error; err != nil {
		tx.Rollback()
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "更新证件状态失败"}, nil
	}

	if err := tx.Commit().Error; err != nil {
		return &pbd.ComplianceAuditResp{Code: 500, Msg: "提交事务失败"}, nil
	}

	// 查询车辆当前状态
	carStatus := int32(0)
	if driver.CarId > 0 {
		var car models.Car
		config.DB.First(&car, driver.CarId)
		carStatus = int32(car.Status)
	}

	approved, total := s.countDocuments(driver.ID)

	return &pbd.ComplianceAuditResp{
		Code:             200,
		Msg:              "合规审核驳回",
		DriverStatus:     bao.DriverStatusPending,
		CarStatus:        carStatus,
		DocumentApproved: int32(approved),
		DocumentTotal:    int32(total),
	}, nil
}

// ComplianceStatus 查询合规审核状态
func (s *Service) ComplianceStatus(ctx context.Context, req *pbd.ComplianceStatusReq) (*pbd.ComplianceStatusResp, error) {
	if req.DriverId <= 0 {
		return &pbd.ComplianceStatusResp{Code: 500, Msg: "司机ID不能为空"}, nil
	}

	// 查询司机
	var driver models.Driver
	if err := config.DB.First(&driver, req.DriverId).Error; err != nil {
		return &pbd.ComplianceStatusResp{Code: 500, Msg: "司机不存在"}, nil
	}

	// 查询车辆信息
	carStatus := int32(0)
	plateNo := ""
	carBrand := ""
	carModel := ""
	if driver.CarId > 0 {
		var car models.Car
		if err := config.DB.First(&car, driver.CarId).Error; err == nil {
			carStatus = int32(car.Status)
			plateNo = car.PlateNo
			carBrand = car.CarBrand
			carModel = car.CarModel
		}
	}

	// 查询证件统计
	approved, pending := s.countDocumentsWithPending(driver.ID)
	total := len(requiredDocTypes)

	return &pbd.ComplianceStatusResp{
		Code:              200,
		Msg:               "查询成功",
		DriverStatus:      int32(driver.Status),
		CarStatus:         carStatus,
		PlateNo:           plateNo,
		CarBrand:          carBrand,
		CarModel:          carModel,
		DocumentApproved:  int32(approved),
		DocumentPending:   int32(pending),
		DocumentTotal:     int32(total),
		RejectReason:      driver.RejectReason,
	}, nil
}

// countDocuments 统计已通过证件数和必要证件总数
func (s *Service) countDocuments(driverID uint) (approved int64, total int) {
	var approvedCount int64
	config.DB.Model(&models.DriverDocument{}).
		Where("driver_id = ? AND status = ?", driverID, models.DocStatusApproved).
		Count(&approvedCount)
	return approvedCount, len(requiredDocTypes)
}

// countDocumentsWithPending 统计已通过、待审核的证件数
func (s *Service) countDocumentsWithPending(driverID uint) (approved int64, pending int64) {
	config.DB.Model(&models.DriverDocument{}).
		Where("driver_id = ? AND status = ?", driverID, models.DocStatusApproved).
		Count(&approved)
	config.DB.Model(&models.DriverDocument{}).
		Where("driver_id = ? AND status = ?", driverID, models.DocStatusPending).
		Count(&pending)
	return
}

// docTypeToName 证件类型转中文名
func docTypeToName(docType string) string {
	switch docType {
	case models.DocTypeDriverLicense:
		return "驾驶证"
	case models.DocTypeVehicleLicense:
		return "行驶证"
	case models.DocTypeVehicleInsp:
		return "车辆年检"
	case models.DocTypeInsurance:
		return "保险单"
	case models.DocTypeIDCardFront:
		return "身份证正面"
	case models.DocTypeIDCardBack:
		return "身份证反面"
	default:
		return docType
	}
}
