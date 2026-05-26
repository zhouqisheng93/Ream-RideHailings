package service

import (
	"context"
	"errors"
	"fmt"
	"taxi25k/common/config"
	"taxi25k/common/constant"
	"taxi25k/common/models"
	"taxi25k/common/pkg"
	"time"

	pbd "taxi25k/common/proto/driver"
)

// 定义空接口
type Service struct {
	pbd.UnimplementedDriverServer
}

// 司机注册
func (s *Service) DriverAdd(ctx context.Context, req *pbd.DriverAddReq) (*pbd.DriverAddResp, error) {
	/*
			Author:衣欣媛
		    Time:5-26
			Description:司机注册-驾龄判断+年龄判断
	*/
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
	if age < constant.DriverMinAge {
		return nil, fmt.Errorf("司机年龄不足%d周岁，当前年龄%d岁，不允许注册", constant.DriverMinAge, age)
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
