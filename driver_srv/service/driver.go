package service

import (
	"context"
	"errors"
	"fmt"
	"taxi25k/common/bao"              //常亮定义包
	"taxi25k/common/config"           //项目配置包
	"taxi25k/common/models"           //数据模型包
	"taxi25k/common/pkg"              //封装工具包
	pbd "taxi25k/common/proto/driver" //proto包
	"time"                            //时间处理包

	"gorm.io/gorm"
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
		return nil, errors.New("手机号已注册为司机")
	}
	config.DB.Model(&models.Driver{}).Where("id_card = ?", req.IdCard).Count(&count)
	if count > 0 {
		return nil, errors.New("身份证已注册为司机")
	}

	//  驾龄校验（示例：必须驾龄≥3年，可根据业务调整）
	// 假设 req.DriverLicenseIssueDate 为驾照初次领证日期（格式如：2006-01-02）
	issueDate, err := time.Parse("2006-01-02", req.DriverLicense)
	if err != nil {
		return nil, errors.New("驾照初次领证日期格式错误，正确格式为：2006-01-02")
	}
	// 计算驾龄（当前年份 - 领证年份）
	driverAge := time.Now().Year() - issueDate.Year()
	// 如果当前日期还没到今年的领证日期，驾龄要减1
	if time.Now().Before(issueDate.AddDate(driverAge, 0, 0)) {
		driverAge--
	}
	// 业务规则：驾龄不足3年，不允许注册
	if driverAge < 3 {
		return nil, errors.New(fmt.Sprintf("驾龄不足，当前驾龄%d年，要求至少3年", driverAge))
	}
	birthdayStr, err := pkg.GetBirthdayFromIdCard(req.IdCard) //GetBirthdayFromIdCard-封装从18位身份证号提取出生日期
	if err != nil {
		return nil, err
	}
	birthday, err := time.Parse("2006-01-02", birthdayStr)
	if err != nil {
		return nil, errors.New("身份证出生日期解析失败")
	}
	age := time.Now().Year() - birthday.Year()
	if time.Now().Before(birthday.AddDate(age, 0, 0)) {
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
		return nil, errors.New("司机注册失败：" + err.Error())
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
		return nil, errors.New("无效的司机ID")
	}
	if req.Status <= 0 {
		return nil, errors.New("无效的审核状态")
	}

	var driverModel models.Driver

	// 2. 开启数据库事务，保证查询+更新的原子性
	tx := config.DB.Begin()
	if tx.Error != nil {
		return nil, errors.New("开启事务失败: " + tx.Error.Error())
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
		return nil, errors.New("查询司机信息失败: " + err.Error())
	}
	if driverModel.ID == 0 {
		tx.Rollback()
		return nil, errors.New("司机不存在")
	}

	// 4. 更新司机审核状态
	driverModel.Status = int(req.Status)
	err = driverModel.UpdatedData(tx)
	if err != nil {
		tx.Rollback()
		return nil, errors.New("更新司机状态失败: " + err.Error())
	}

	// 5. 提交事务
	if err := tx.Commit().Error; err != nil {
		return nil, errors.New("提交事务失败: " + err.Error())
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
		return nil, errors.New("无效的司机ID")
	}
	// 经纬度合法性校验（纬度：-90~90，经度：-180~180）
	if req.CurrentLat < -90 || req.CurrentLat > 90 || req.CurrentLng < -180 || req.CurrentLng > 180 {
		return nil, errors.New("无效的经纬度参数")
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
		return nil, errors.New("司机不存在")
	}
	// 4. 增量更新位置（仅更新经纬度字段，减少锁竞争和数据写入量）
	// 方式1：GORM 增量更新（推荐，仅更新指定字段）
	err = tx.Model(&driverModel).
		Where("id = ?", req.DriverId).
		Updates(map[string]interface{}{
			"current_lat": req.CurrentLat,
			"current_lng": req.CurrentLng,
			"updated_at":  time.Now(), // 同时更新修改时间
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
	var respList []*pbd.DriverInfo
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
		return nil, errors.New("该司机查询失败")
	}

	if DriverModel.ID == 0 {
		return nil, errors.New("该司机不存在")
	}
	//加redis分布式锁
	lock := fmt.Sprintf("%d:%d", req.OrderId, req.DriverId)
	locked, err := config.RDB.SetNX(config.Ctx, lock, 1, 5*time.Second).Result()
	if err != nil || !locked {
		return nil, errors.New("订单已被其他司机抢走")
	}

	defer config.RDB.Del(config.Ctx, lock)

	if DriverModel.Status != 2 || DriverModel.OnlineStatus != 2 {
		return nil, errors.New("司机当前状态必须正常+当前在线才允许接单")
	}

	var OrderModel models.Order
	err = OrderModel.FindDateByOrderNo(config.DB, req.OrderId)
	if err != nil {
		return nil, errors.New("订单查询失败")
	}

	if OrderModel.OrderStatus != 1 {
		return nil, errors.New("订单已被其他司机接走")
	}

	tx := config.DB.Begin()

	OrderModel.OrderStatus = 2
	err = OrderModel.UpdateOrderStatus(tx)
	if err != nil {
		tx.Rollback()
		return nil, errors.New("订单状态修改失败")
	}

	DriverModel.CurrentLng = req.CurrentLng
	DriverModel.CurrentLat = req.CurrentLat
	DriverModel.Status = 3

	err = DriverModel.UpdateDriverStatus(tx)
	if err != nil {
		tx.Rollback()
		return nil, errors.New("司机状态以及位置更新失败")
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
		return nil, errors.New("订单ID不合法")
	}
	if req.DriverId <= 0 {
		return nil, errors.New("司机ID不合法")
	}

	if !validLngLat(req.EndLng, req.EndLat) {
		return nil, errors.New("结束经纬度不合法")
	}
	if req.Distance <= 0 || req.Duration <= 0 {
		return nil, errors.New("行程里程或时长不合法")
	}

	var DriverModel models.Driver
	err := DriverModel.FindDriverByID(config.DB, req.DriverId)
	if err != nil {
		return nil, errors.New("该司机查询失败")
	}
	if DriverModel.ID == 0 {
		return nil, errors.New("该司机不存在")
	}
	if DriverModel.Status != 2 || DriverModel.OnlineStatus != 3 {
		return nil, errors.New("司机当前状态必须正常+接单中才允许完成行程")
	}

	tx := config.DB.Begin()
	if tx.Error != nil {
		return nil, errors.New("订单事务开启失败")
	}

	var OrderModel models.Order
	if err = OrderModel.FindByIDForUpdate(tx, req.OrderId); err != nil {
		tx.Rollback()
		return nil, errors.New("订单查询失败")
	}
	if OrderModel.DriverId != int(req.DriverId) {
		tx.Rollback()
		return nil, errors.New("司机与订单不匹配")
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
		return nil, errors.New("司机状态以及位置更新失败")
	}
	if err := tx.Commit().Error; err != nil {
		return nil, errors.New("订单结算事务提交失败")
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
		return nil, errors.New("订单ID不合法")
	}
	if req.DriverId <= 0 {
		return nil, errors.New("司机ID不合法")
	}

	var DriverModel models.Driver
	err := DriverModel.FindDriverByID(config.DB, req.DriverId)
	if err != nil {
		return nil, errors.New("该司机查询失败")
	}
	if DriverModel.ID == 0 {
		return nil, errors.New("该司机不存在")
	}
	if DriverModel.Status != 2 {
		return nil, errors.New("司机当前状态异常")
	}

	tx := config.DB.Begin()
	if tx.Error != nil {
		return nil, errors.New("订单事务开启失败")
	}

	var OrderModel models.Order
	if err = OrderModel.FindByIDForUpdate(tx, req.OrderId); err != nil {
		tx.Rollback()
		return nil, errors.New("订单查询失败")
	}
	if OrderModel.DriverId != int(req.DriverId) {
		tx.Rollback()
		return nil, errors.New("司机与订单不匹配")
	}
	if err = OrderModel.Cancel(tx); err != nil {
		tx.Rollback()
		return nil, err
	}

	DriverModel.OnlineStatus = 2
	if err = DriverModel.UpdateDriverStatus(tx); err != nil {
		tx.Rollback()
		return nil, errors.New("司机状态更新失败")
	}
	if err := tx.Commit().Error; err != nil {
		return nil, errors.New("订单取消事务提交失败")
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
