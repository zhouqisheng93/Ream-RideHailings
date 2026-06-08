package service

import (
	"context"
	"errors"
	"strconv"
	"taxi25k/common/pkg"
	"taxi25k/common/pkg/consts"

	"gorm.io/gorm"

	"taxi25k/common/models"

	"taxi25k/common/config"
	pbp "taxi25k/common/proto/personnel"

	"taxi25k/personnel-srv/dao"
	"time"
)

var (
	ErrPersonnelIDEmpty   = errors.New("人员ID不能为空")
	ErrNoSelection        = errors.New("未选择要操作的人员")
	ErrQueryFailed        = errors.New("查询人员列表失败")
	ErrPersonnelNotFound  = errors.New("人员不存在")
	ErrQueryPersonnel     = errors.New("查询人员失败")
	ErrCreateFailed       = errors.New("创建人员失败")
	ErrBatchOpFailed      = errors.New("批量操作失败")
)

// PersonnelService 人员管理微服务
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

// ===================== 基础接口 =====================

func (s *PersonnelService) Greet(ctx context.Context, req *pbp.StreamReq) (*pbp.StreamResp, error) {
	return &pbp.StreamResp{Greet: "personnel service running"}, nil
}

// ===================== 司机列表 =====================

// ListDrivers 司机列表查询（支持关键字搜索、按类型/状态过滤、分页）
func (s *PersonnelService) ListDrivers(ctx context.Context, req *pbp.ListDriversReq) (*pbp.ListDriversResp, error) {
	page := int(req.Page)
	pageSize := int(req.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	list, total, err := s.dao.ListDrivers(req.Keyword, req.DriverType, req.OnlineStatus, page, pageSize)
	if err != nil {
		return nil, errors.New("查询司机列表失败")
	}

	// 批量查询司机扩展信息
	ids := make([]uint, 0, len(list))
	for _, p := range list {
		ids = append(ids, p.ID)
	}
	driverMap, _ := s.dao.GetDriverDetailsByPersonnelIDs(ids)

	items := make([]*pbp.DriverItem, 0, len(list))
	for _, p := range list {
		item := &pbp.DriverItem{
			Id:           int64(p.ID),
			Name:         p.Name,
			Phone:        p.Phone,
			Score:        5.0,
			RegisterTime: p.CreatedAt.Format(time.RFC3339),
		}
		if de, ok := driverMap[p.ID]; ok {
			item.DriverType = de.DriverType
			item.OnlineStatus = de.OnlineStatus
			item.Score = de.Score
		}
		items = append(items, item)
	}

	return &pbp.ListDriversResp{
		Code:    200,
		Message: "列表查询成功",
		List:    items,
		Total:   total,
	}, nil
}

// ===================== 人员详情 =====================

// GetPersonnelDetail 获取人员详情（含角色列表，司机联动展示车辆信息）
func (s *PersonnelService) GetPersonnelDetail(ctx context.Context, req *pbp.GetPersonnelDetailReq) (*pbp.GetPersonnelDetailResp, error) {
	if req.Id <= 0 {
		return nil, ErrPersonnelIDEmpty
	}

	p, err := s.dao.GetPersonnelByID(req.Id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPersonnelNotFound
		}
		return nil, ErrQueryPersonnel
	}

	roleTypes, _ := s.dao.GetRoleTypesByPersonnelID(p.ID)

	info := &pbp.PersonnelInfo{
		Id:        int64(p.ID),
		UserNo:    p.UserNo,
		Name:      p.Name,
		Phone:     p.Phone,
		IdCard:    p.IDCard,
		Status:    int32(p.Status),
		CreatedAt: p.CreatedAt.Format(time.RFC3339),
		Roles:     roleTypes,
	}

	resp := &pbp.GetPersonnelDetailResp{
		Code:      200,
		Message:   "success",
		Personnel: info,
	}

	// 司机角色：联动查询司机扩展信息和车辆
	for _, rt := range roleTypes {
		if rt == consts.RoleDriver {
			de, err := s.dao.GetDriverExtByPersonnelID(p.ID)
			if err == nil && de != nil {
				driverDetail := &pbp.DriverDetail{
					PersonnelId:   int64(p.ID),
					DriverType:    de.DriverType,
					OnlineStatus:  int32(de.OnlineStatus),
					Score:         de.Score,
					DriverLicense: de.DriverLicense,
					RegisterTime:  de.CreatedAt.Format(time.RFC3339),
				}
				if de.Vehicle != nil {
					driverDetail.CarNo = de.Vehicle.CarNo
					driverDetail.CarModel = de.Vehicle.CarModel
				}
				resp.Driver = driverDetail
			}
			break
		}
	}
	return resp, nil
}

// ===================== 批量操作 =====================

// BatchUpdateStatus 批量更新司机在线状态
func (s *PersonnelService) BatchUpdateStatus(ctx context.Context, req *pbp.BatchUpdateStatusReq) (*pbp.BatchUpdateStatusResp, error) {
	if len(req.Ids) == 0 {
		return nil, errors.New("未选择司机")
	}
	if req.OnlineStatus != 0 && req.OnlineStatus != 1 {
		return nil, errors.New("在线状态参数非法")
	}

	rowsAffected, err := s.dao.BatchUpdateDriverOnlineStatus(req.Ids, req.OnlineStatus)
	if err != nil {
		return nil, errors.New("批量更新失败")
	}

	return &pbp.BatchUpdateStatusResp{
		Code:         200,
		Message:      "批量更新成功",
		UpdatedCount: rowsAffected,
	}, nil
}

// BatchDelete 批量软删除人员
func (s *PersonnelService) BatchDelete(ctx context.Context, req *pbp.BatchDeleteReq) (*pbp.BatchDeleteResp, error) {
	if len(req.Ids) == 0 {
		return nil, errors.New("未选择要删除的人员")
	}

	deleted, err := s.dao.BatchDeletePersonnel(req.Ids)
	if err != nil {
		return nil, errors.New("批量删除失败")
	}

	return &pbp.BatchDeleteResp{
		Code:         200,
		Message:      "批量删除成功",
		DeletedCount: deleted,
	}, nil
}

// BatchSwitchAccount 批量启用/禁用账号
func (s *PersonnelService) BatchSwitchAccount(ctx context.Context, req *pbp.BatchSwitchAccountReq) (*pbp.BatchSwitchAccountResp, error) {
	if len(req.Ids) == 0 {
		return nil, ErrNoSelection
	}
	if req.Status != 0 && req.Status != 1 {
		return nil, errors.New("状态值非法，请传入 0(禁用) 或 1(启用)")
	}

	updated, err := s.dao.BatchUpdateAccountStatus(req.Ids, int8(req.Status))
	if err != nil {
		return nil, ErrBatchOpFailed
	}

	action := "启用"
	if req.Status == 0 {
		action = "禁用"
	}
	return &pbp.BatchSwitchAccountResp{
		Code:         200,
		Message:      "批量" + action + "成功",
		UpdatedCount: updated,
	}, nil
}

// ===================== 角色管理 =====================

// AssignEmployeeRole 为用户分配角色（支持一人多角色，事务保证原子性）
func (s *PersonnelService) AssignEmployeeRole(ctx context.Context, req *pbp.AssignEmployeeRoleReq) (*pbp.AssignEmployeeRoleResp, error) {
	if req.PersonnelId <= 0 {
		return nil, ErrPersonnelIDEmpty
	}
	if len(req.RoleTypes) == 0 {
		return nil, errors.New("至少分配一个角色")
	}
	// 校验角色类型合法性
	for _, rt := range req.RoleTypes {
		if _, ok := consts.RoleNameMap[rt]; !ok {
			return nil, errors.New("无效的角色类型: " + strconv.Itoa(int(rt)))
		}
	}

	if _, err := s.dao.AssignRolesToPersonnel(uint(req.PersonnelId), req.RoleTypes); err != nil {
		return nil, errors.New("角色分配失败")
	}

	return &pbp.AssignEmployeeRoleResp{
		Code:    200,
		Message: "角色分配成功",
	}, nil
}

// ListPersonnelByRole 按角色类型查询人员列表
func (s *PersonnelService) ListPersonnelByRole(ctx context.Context, req *pbp.ListPersonnelByRoleReq) (*pbp.ListPersonnelByRoleResp, error) {
	page := int(req.Page)
	pageSize := int(req.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	list, total, err := s.dao.ListPersonnelByRoles(req.RoleTypes, req.Keyword, page, pageSize)
	if err != nil {
		return nil, ErrQueryFailed
	}

	items := make([]*pbp.PersonnelInfo, 0, len(list))
	for _, p := range list {
		roles, _ := s.dao.GetRoleTypesByPersonnelID(p.ID)
		items = append(items, &pbp.PersonnelInfo{
			Id:        int64(p.ID),
			UserNo:    p.UserNo,
			Name:      p.Name,
			Phone:     p.Phone,
			IdCard:    p.IDCard,
			Status:    int32(p.Status),
			CreatedAt: p.CreatedAt.Format(time.RFC3339),
			Roles:     roles,
		})
	}

	return &pbp.ListPersonnelByRoleResp{
		Code:    200,
		Message: "查询成功",
		List:    items,
		Total:   total,
	}, nil
}

// ===================== 人员创建 =====================

// CreatePersonnel 创建人员（使用策略模式处理角色差异）
func (s *PersonnelService) CreatePersonnel(ctx context.Context, req *pbp.CreatePersonnelReq) (*pbp.CreatePersonnelResp, error) {
	// 校验必填字段
	if req.Name == "" || req.Phone == "" || req.IdCard == "" {
		return nil, errors.New("姓名、手机号、身份证号不能为空")
	}

	// 唯一性校验
	if _, err := s.dao.GetPersonnelByPhone(req.Phone); err == nil {
		return nil, errors.New("手机号已被注册")
	}
	if _, err := s.dao.GetPersonnelByIDCard(req.IdCard); err == nil {
		return nil, errors.New("身份证号已被注册")
	}

	// 密码加密（bcrypt）
	hashedPwd, _ := pkg.HashPassword(req.Password)

	// 生成人员编号（雪花算法，全局唯一）
	userNo := pkg.Snow()

	p := &models.Personnel{
		UserNo:   strconv.FormatInt(userNo, 10),
		Name:     req.Name,
		Phone:    req.Phone,
		IDCard:   req.IdCard,
		Password: hashedPwd,
		Status:   1,
	}
	if err := s.dao.CreatePersonnel(p); err != nil {
		return nil, ErrCreateFailed
	}

	// 通过策略模式处理各角色的特有逻辑（校验+创建后操作）
	if len(req.RoleTypes) > 0 {
		extra := map[string]interface{}{
			"driver_type":    req.DriverType,
			"driver_license": req.DriverLicense,
			"car_no":         req.CarNo,
			"car_model":      req.CarModel,
		}
		for _, rt := range req.RoleTypes {
			if behavior, ok := GetRoleBehavior(rt); ok {
				// 策略校验
				if err := behavior.Validate(p); err != nil {
					return nil, err
				}
				// 策略后续操作（如司机创建扩展信息）
				if err := behavior.AfterCreate(config.DB, p, extra); err != nil {
					return nil, errors.New("角色初始化失败")
				}
			}
		}
		// 分配角色关联
		s.dao.AssignRolesToPersonnel(p.ID, req.RoleTypes)
	}

	return &pbp.CreatePersonnelResp{
		Code:    200,
		Message: "创建成功",
		Id:      int64(p.ID),
	}, nil
}

// ===================== 调度员 =====================

// DispatcherLogin 调度员独立登录（手机号+密码+角色校验）
func (s *PersonnelService) DispatcherLogin(ctx context.Context, req *pbp.DispatcherLoginReq) (*pbp.DispatcherLoginResp, error) {
	if req.Username == "" || req.Password == "" {
		return nil, errors.New("用户名或密码不能为空")
	}

	// 根据手机号查找人员
	p, err := s.dao.GetPersonnelByPhone(req.Username)
	if err != nil {
		return nil, errors.New("用户名错误")
	}

	// 密码校验（兼容旧版MD5和新版bcrypt）
	if !pkg.CheckPassword(req.Password, p.Password) && p.Password != pkg.MD5(req.Password) {
		return nil, errors.New("密码错误")
	}

	// 角色校验：必须有调度员角色
	roleTypes, err := s.dao.GetRoleTypesByPersonnelID(p.ID)
	if err != nil {
		return nil, errors.New("查询角色失败")
	}
	hasDispatcherRole := false
	for _, rt := range roleTypes {
		if rt == consts.RoleDispatcher {
			hasDispatcherRole = true
			break
		}
	}
	if !hasDispatcherRole {
		return nil, errors.New("无调度员权限，禁止登录")
	}

	// 生成Token

	token, err := pkg.TokenHandler(strconv.Itoa(int(p.ID)), consts.RoleDispatcher)

	if err != nil {
		return nil, errors.New("token生成失败")
	}

	return &pbp.DispatcherLoginResp{
		Code:    200,
		Message: "登录成功",
		Token:   token,
		UserId:  int64(p.ID),
	}, nil
}

// ===================== 通用搜索 =====================

// SearchPersonnel 通用人员搜索（支持关键字+角色过滤）
func (s *PersonnelService) SearchPersonnel(ctx context.Context, req *pbp.SearchPersonnelReq) (*pbp.SearchPersonnelResp, error) {
	page := int(req.Page)
	pageSize := int(req.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	var roleTypes []int32
	if req.RoleType > 0 {
		roleTypes = []int32{req.RoleType}
	}

	list, total, err := s.dao.ListPersonnelByRoles(roleTypes, req.Keyword, page, pageSize)
	if err != nil {
		return nil, errors.New("搜索失败")
	}

	items := make([]*pbp.PersonnelInfo, 0, len(list))
	for _, p := range list {
		roles, _ := s.dao.GetRoleTypesByPersonnelID(p.ID)
		items = append(items, &pbp.PersonnelInfo{
			Id:        int64(p.ID),
			UserNo:    p.UserNo,
			Name:      p.Name,
			Phone:     p.Phone,
			IdCard:    p.IDCard,
			Status:    int32(p.Status),
			CreatedAt: p.CreatedAt.Format(time.RFC3339),
			Roles:     roles,
		})
	}

	return &pbp.SearchPersonnelResp{
		Code:    200,
		Message: "搜索成功",
		List:    items,
		Total:   total,
	}, nil
}
