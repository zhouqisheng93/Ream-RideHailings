package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"taxi25k/common/config"
	"taxi25k/common/models"
	"taxi25k/common/pkg/consts"

	pbp "taxi25k/common/proto/personnel"
	"taxi25k/personnel-srv/dao"
)

// PersonnelService 人员管理微服务（乘客端+司机端）
type PersonnelService struct {
	pbp.UnimplementedPersonnelServer
	dao *dao.PersonnelDAO
}

// NewPersonnelService 创建服务实例
func NewPersonnelService() *PersonnelService {
	return &PersonnelService{
		dao: dao.NewPersonnelDAO(config.DB),
	}
}

// ===================== 健康检查 =====================

func (s *PersonnelService) Greet(ctx context.Context, req *pbp.StreamReq) (*pbp.StreamResp, error) {
	return &pbp.StreamResp{Greet: "personnel service running"}, nil
}

// ===================== 人员详情 =====================

// GetPersonnelDetail 获取人员详情（含角色列表，司机联动车辆信息，乘客联动偏好+常用地址）
func (s *PersonnelService) GetPersonnelDetail(ctx context.Context, req *pbp.GetPersonnelDetailReq) (*pbp.GetPersonnelDetailResp, error) {
	if req.Id <= 0 {
		return nil, errors.New("人员ID不能为空")
	}

	p, err := s.dao.GetPersonnelByID(req.Id)
	if err != nil {
		return nil, errors.New("查询人员失败")
	}
	if p == nil {
		return nil, errors.New("人员不存在")
	}

	roleTypes, _ := s.dao.GetRoleTypesByPersonnelID(p.ID)

	// 如果 roles 为空，主动探测 driver_details / passenger_exts 表，自动补全角色
	if len(roleTypes) == 0 {
		dd, _ := s.dao.GetDriverDetailByPersonnelID(p.ID)
		if dd != nil {
			roleTypes = append(roleTypes, consts.RoleDriver)
		}
		pe, _ := s.dao.GetPassengerExtByPersonnelID(p.ID)
		if pe != nil {
			roleTypes = append(roleTypes, consts.RolePassenger)
		}
	}

	resp := &pbp.GetPersonnelDetailResp{
		Code:    200,
		Message: "人员详情查询成功",
		Personnel: &pbp.PersonnelInfo{
			Id:        int64(p.ID),
			UserNo:    p.UserNo,
			Name:      p.Name,
			Phone:     p.Phone,
			IdCard:    p.IDCard,
			Status:    int32(p.Status),
			CreatedAt: p.CreatedAt.Format(time.RFC3339),
			Roles:     roleTypes,
			Email:     p.Email,
		},
	}

	// 司机角色：联动查询司机扩展信息和车辆
	if hasRole(roleTypes, consts.RoleDriver) {
		dd, _ := s.dao.GetDriverDetailByPersonnelID(p.ID)
		if dd != nil {
			driverDetail := &pbp.DriverDetail{
				PersonnelId:   int64(p.ID),
				DriverType:    dd.DriverType,
				OnlineStatus:  dd.OnlineStatus,
				Score:         dd.Score,
				DriverLicense: dd.DriverLicense,
				RegisterTime:  dd.CreatedAt.Format(time.RFC3339),
				AuditStatus:   dd.AuditStatus,
				RejectReason:  dd.RejectReason,
			}
			if dd.Vehicle != nil {
				driverDetail.CarNo = dd.Vehicle.CarNo
				driverDetail.CarModel = dd.Vehicle.CarModel
			}
			resp.Driver = driverDetail
		}
	}

	// 乘客角色：联动查询乘客扩展信息和常用地址
	if hasRole(roleTypes, consts.RolePassenger) {
		pe, _ := s.dao.GetPassengerExtByPersonnelID(p.ID)
		if pe != nil {
			passengerInfo := &pbp.PassengerExtInfo{
				PersonnelId:       int64(p.ID),
				PaymentPreference: pe.PaymentPreference,
				UpdatedAt:         pe.UpdatedAt.Format(time.RFC3339),
			}
			if len(pe.CommonAddresses) > 0 {
				passengerInfo.CommonAddresses = make([]*pbp.CommonAddress, 0, len(pe.CommonAddresses))
				for _, addr := range pe.CommonAddresses {
					passengerInfo.CommonAddresses = append(passengerInfo.CommonAddresses, &pbp.CommonAddress{
						Label:   addr.Label,
						Address: addr.Address,
						Lat:     addr.Lat,
						Lng:     addr.Lng,
					})
				}
			}
			resp.Passenger = passengerInfo
		}
	}

	return resp, nil
}

// ===================== 乘客端：资料更新 =====================

// UpdatePassengerProfile 乘客资料更新（姓名、联系方式、常用地址、支付偏好）
func (s *PersonnelService) UpdatePassengerProfile(ctx context.Context, req *pbp.UpdatePassengerProfileReq) (*pbp.UpdatePassengerProfileResp, error) {
	if req.UserId <= 0 {
		return nil, errors.New("用户ID不能为空")
	}

	// 查询人员
	p, err := s.dao.GetPersonnelByID(req.UserId)
	if err != nil {
		return nil, errors.New("查询用户失败")
	}
	if p == nil {
		return nil, errors.New("用户不存在")
	}

	// 更新人员基础信息
	personnelUpdates := map[string]interface{}{}
	if req.Name != "" {
		personnelUpdates["name"] = req.Name
	}
	if req.Phone != "" {
		personnelUpdates["phone"] = req.Phone
	}
	if req.Email != "" {
		personnelUpdates["email"] = req.Email
	}
	if len(personnelUpdates) > 0 {
		if err := s.dao.UpdatePersonnel(int64(p.ID), personnelUpdates); err != nil {
			return nil, errors.New("更新用户信息失败")
		}
	}

	// 确保乘客扩展记录存在，不存在则创建
	pe, _ := s.dao.GetPassengerExtByPersonnelID(p.ID)
	if pe == nil {
		pe = &models.PassengerExt{
			PersonnelID:       p.ID,
			PaymentPreference: req.PaymentPreference,
		}
		if err := s.dao.CreatePassengerExt(pe); err != nil {
			return nil, errors.New("创建乘客扩展信息失败")
		}
	} else {
		// 更新支付偏好
		passengerUpdates := map[string]interface{}{}
		if req.PaymentPreference != "" {
			passengerUpdates["payment_preference"] = req.PaymentPreference
		}
		if len(passengerUpdates) > 0 {
			if err := s.dao.UpdatePassengerExt(p.ID, passengerUpdates); err != nil {
				return nil, errors.New("更新乘客偏好失败")
			}
		}
	}

	// 更新常用地址（先删后增，保证一致性）
	if len(req.CommonAddresses) > 0 {
		if err := s.dao.ReplaceCommonAddresses(p.ID, req.CommonAddresses); err != nil {
			return nil, errors.New("更新常用地址失败")
		}
	}

	// 确保乘客角色已分配
	if err := s.dao.EnsureRole(p.ID, consts.RolePassenger); err != nil {
		return nil, errors.New("分配乘客角色失败")
	}

	now := time.Now().Format(time.RFC3339)
	return &pbp.UpdatePassengerProfileResp{
		Code:             200,
		Message:          "更新成功",
		UpdatedTimestamp: now,
	}, nil
}

// ===================== 司机端：资质提交 =====================

// SubmitDriverAuth 司机资质提交（注册与资质信息提交，触发审核流程）
func (s *PersonnelService) SubmitDriverAuth(ctx context.Context, req *pbp.SubmitDriverAuthReq) (*pbp.SubmitDriverAuthResp, error) {
	if req.DriverId <= 0 {
		return nil, errors.New("司机ID不能为空")
	}
	if req.DriverName == "" || req.IdCardNumber == "" {
		return nil, errors.New("司机姓名和身份证号不能为空")
	}

	// 查询人员
	p, err := s.dao.GetPersonnelByID(req.DriverId)
	if err != nil {
		return nil, errors.New("查询人员失败")
	}
	if p == nil {
		return nil, errors.New("人员不存在")
	}

	// 更新人员基础信息（姓名、身份证）
	if err := s.dao.UpdatePersonnel(int64(p.ID), map[string]interface{}{
		"name":    req.DriverName,
		"id_card": req.IdCardNumber,
	}); err != nil {
		return nil, errors.New("更新人员基础信息失败")
	}

	// 查询或创建司机扩展信息
	dd, _ := s.dao.GetDriverDetailByPersonnelID(p.ID)
	var auditID int64

	if dd == nil {
		// 首次提交：创建司机扩展信息
		dd = &models.DriverDetail{
			PersonnelID:   p.ID,
			DriverType:    req.DriverType,
			DriverLicense: req.LicenseDetail,
			AuditStatus:   1, // 待审核
			Score:         5.0,
		}
		// 关联车辆
		if req.CarNo != "" {
			v, err := s.dao.FindOrCreateVehicle(req.CarNo, req.CarModel)
			if err != nil {
				return nil, errors.New("创建车辆信息失败")
			}
			dd.VehicleID = v.ID
		}
		if err := s.dao.CreateDriverDetail(dd); err != nil {
			return nil, errors.New("创建司机信息失败")
		}
		auditID = int64(dd.ID)
	} else {
		// 重新提交：更新司机扩展信息，重置审核状态
		driverUpdates := map[string]interface{}{
			"driver_type":    req.DriverType,
			"driver_license": req.LicenseDetail,
			"audit_status":   1, // 重置为待审核
			"reject_reason":  "",
		}
		if req.CarNo != "" {
			v, err := s.dao.FindOrCreateVehicle(req.CarNo, req.CarModel)
			if err != nil {
				return nil, errors.New("创建车辆信息失败")
			}
			driverUpdates["vehicle_id"] = v.ID
		}
		if err := s.dao.UpdateDriverDetail(p.ID, driverUpdates); err != nil {
			return nil, errors.New("更新司机信息失败")
		}
		auditID = int64(dd.ID)
	}

	// 确保司机角色已分配
	if err := s.dao.EnsureRole(p.ID, consts.RoleDriver); err != nil {
		return nil, errors.New("分配司机角色失败")
	}

	return &pbp.SubmitDriverAuthResp{
		Code:        200,
		Message:     "资质提交成功，等待审核",
		AuditId:     auditID,
		AuditStatus: "Pending",
	}, nil
}

// ===================== 司机端：状态变更 =====================

// UpdateDriverStatus 司机状态变更（在线/离线/接单中）
func (s *PersonnelService) UpdateDriverStatus(ctx context.Context, req *pbp.UpdateDriverStatusReq) (*pbp.UpdateDriverStatusResp, error) {
	if req.DriverId <= 0 {
		return nil, errors.New("司机ID不能为空")
	}
	// 校验状态值合法性：0离线 1在线 2接单中
	if req.CurrentStatus < 0 || req.CurrentStatus > 2 {
		return nil, errors.New("状态值非法，仅支持 0(离线) 1(在线) 2(接单中)")
	}

	// 查询人员
	p, err := s.dao.GetPersonnelByID(req.DriverId)
	if err != nil {
		return nil, errors.New("查询人员失败")
	}
	if p == nil {
		return nil, errors.New("人员不存在")
	}

	// 确认是司机角色
	isDriver, err := s.dao.HasRole(p.ID, consts.RoleDriver)
	if err != nil {
		return nil, errors.New("查询角色失败")
	}

	if !isDriver {
		return nil, errors.New("该人员不是司机，无法变更司机状态")
	}

	// 检查司机是否已通过审核
	dd, _ := s.dao.GetDriverDetailByPersonnelID(p.ID)
	if dd == nil {
		return nil, errors.New("司机信息不存在，请先提交资质")
	}
	fmt.Println("============================")
	fmt.Println(dd.AuditStatus)
	if dd.AuditStatus != 2 {
		return nil, errors.New("司机未通过审核，无法变更状态")
	}

	// 更新司机在线状态
	if err := s.dao.UpdateDriverDetail(p.ID, map[string]interface{}{
		"online_status": req.CurrentStatus,
	}); err != nil {
		return nil, errors.New("状态更新失败")
	}

	now := time.Now().Format(time.RFC3339)
	return &pbp.UpdateDriverStatusResp{
		Code:          200,
		Message:       "状态更新成功",
		NewStatus:     req.CurrentStatus,
		EffectiveTime: now,
	}, nil
}

// ===================== 工具方法 =====================

// hasRole 检查角色列表中是否包含指定角色
func hasRole(roleTypes []int32, target int32) bool {
	for _, rt := range roleTypes {
		if rt == target {
			return true
		}
	}
	return false
}
