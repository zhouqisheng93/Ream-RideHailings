package service

import (
	"context"
	"errors"
	"taxi25k/common/config"
	"taxi25k/common/models"

	pbd "taxi25k/common/proto/driver"
)

// 定义空接口
type Service struct {
	pbd.UnimplementedDriverServer
}

// 司机注册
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

// 司机审核
func (s *Service) DriverAudit(ctx context.Context, req *pbd.DriverAuditRequest) (*pbd.CommonResponse, error) {
	var DriverModel models.Driver
	// 1. 校验司机是否存在
	err := DriverModel.FindById(config.DB, req.DriverId)
	if err != nil {
		return nil, errors.New("司机查询失败")
	}
	if DriverModel.ID == 0 {
		return nil, errors.New("司机不存在")
	}
	// 2. 更新司机状态
	DriverModel.Status = int(req.Status)
	err = DriverModel.UpdatedData(config.DB)
	if err != nil {
		return nil, errors.New("司机审核失败: " + err.Error())
	}
	// 3. 返回成功
	return &pbd.CommonResponse{
		Code: 0,
		Msg:  "司机审核成功",
	}, nil
}

// 司机更新位置
func (s *Service) DriverUpdateLocation(ctx context.Context, req *pbd.DriverUpdateLocationRequest) (*pbd.CommonResponse, error) {
	var DriverModel models.Driver

	// 1. 校验司机是否存在
	err := DriverModel.FindById(config.DB, req.DriverId)
	if err != nil {
		return nil, errors.New("司机查询失败")
	}
	if DriverModel.ID == 0 {
		return nil, errors.New("司机不存在")
	}

	// 2. 更新司机位置
	DriverModel.CurrentLat = req.CurrentLat
	DriverModel.CurrentLng = req.CurrentLng
	err = DriverModel.UpdatedData(config.DB)
	if err != nil {
		return nil, errors.New("位置更新失败: " + err.Error())
	}

	// 3. 返回成功
	return &pbd.CommonResponse{
		Code: 0,
		Msg:  "司机位置更新成功",
	}, nil
}

// 司机列表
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
