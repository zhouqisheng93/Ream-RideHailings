package service

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"strconv"
	"taxi25k/common/pkg"

	"taxi25k/common/config"
	"taxi25k/common/pkg/consts"
	pbp "taxi25k/common/proto/personnel" //注意这个路径

	"taxi25k/personnel-srv/dao"
	"time"
)

// 定义空接口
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

// 实现方法
func (s *PersonnelService) Greet(ctx context.Context, req *pbp.StreamReq) (resp *pbp.StreamResp, err error) {

	return &pbp.StreamResp{
		Greet: "",
	}, nil
}

// ListDrivers 司机列表查询（员工、调度员）
func (s *PersonnelService) ListDrivers(ctx context.Context, req *pbp.ListDriversReq) (resp *pbp.ListDriversResp, err error) {

	// 1. 分页参数兜底：页码/页大小非法时设置默认值
	page := int(req.Page)
	pageSize := int(req.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	// 2. 调用DAO层查询人员基础列表+总数据量
	list, total, err := s.dao.ListDrivers(req.Keyword, req.DriverType, req.OnlineStatus, page, pageSize)
	if err != nil {
		return nil, errors.New("查询司机列表失败")
	}

	// 3. 收集当前页所有司机的人员ID，用于批量查扩展信息
	var ids []uint
	for _, p := range list {
		ids = append(ids, p.ID)
	}

	// 4. 批量查询司机扩展信息，返回ID映射map（key=personnel_id）
	driverMap, err := s.dao.GetDriverDetailsByPersonnelIDs(ids)
	if err != nil {
		return nil, errors.New("查询司机扩展信息失败")
	}
	// 5. 遍历人员基础数据，组装前端返回结构体
	var items []*pbp.DriverItem
	for _, p := range list {
		item := &pbp.DriverItem{
			Id:           int64(p.ID),
			Name:         p.Name,
			Phone:        p.Phone,
			Score:        5.0, // 默认分数
			RegisterTime: p.CreatedAt.Format(time.RFC3339),
		}
		// 从map取出对应司机扩展信息，覆盖司机独有字段
		if de, ok := driverMap[p.ID]; ok {
			item.DriverType = int32(de.CarType)
			item.OnlineStatus = int32(de.OnlineStatus)
			item.Score = de.Score
		}
		items = append(items, item)
		items = append(items, item)
	}

	return &pbp.ListDriversResp{
		Code:    200,
		Message: "列表查询成功",
		List:    items,
		Total:   total,
	}, nil
}

// GetPersonnelDetail 人员详情查询
func (s *PersonnelService) GetPersonnelDetail(ctx context.Context, req *pbp.GetPersonnelDetailReq) (*pbp.GetPersonnelDetailResp, error) {
	//1-参数校验
	if req.Id <= 0 {
		return nil, errors.New("人员ID不能为空")
	}

	//2-查询人员基础信息
	p, err := s.dao.GetPersonnelByID(req.Id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("人员不存在")
		}
		return nil, errors.New("查询人员失败")
	}

	// 3-查询该人员拥有的全部角色类型数组
	roleTypes, _ := s.dao.GetRoleTypesByPersonnelID(p.ID)

	//4- 组装通用人员基础信息（所有角色共用字段）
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

	// 初始化响应体，先塞入基础人员信息
	resp := &pbp.GetPersonnelDetailResp{
		Code:      200,
		Message:   "success",
		Personnel: info,
	}

	//5-判断：如果该人员是司机，额外查询司机扩展信息 (如果是司机，联动展示司机详情)
	for _, rt := range roleTypes {
		if rt == consts.RoleDriver { // 匹配司机角色常量
			// 查询司机扩展信息，同时预加载关联车辆
			de, err := s.dao.GetDriverExtByPersonnelID(p.ID)
			if err == nil && de != nil {
				// 组装司机专属详情
				driverDetail := &pbp.DriverDetail{
					PersonnelId:   int64(p.ID),
					DriverType:    de.DriverType,
					OnlineStatus:  de.OnlineStatus,
					Score:         de.Score,
					DriverLicense: de.DriverLicense,
					RegisterTime:  de.CreatedAt.Format(time.RFC3339),
				}
				// 嵌套车辆信息（de.Vehicle是一对一关联车辆表）
				if de.Vehicle != nil {
					driverDetail.CarNo = de.Vehicle.CarNo
					driverDetail.CarModel = de.Vehicle.CarModel
				}
				// 把司机详情塞入响应体
				resp.Driver = driverDetail // 找到司机角色后跳出循环，无需遍历剩余角色
			}
			break
		}
	}
	return &pbp.GetPersonnelDetailResp{
		Code:      200,
		Message:   "人员详情查询查询成功",
		Personnel: info,
		Driver:    resp.Driver, // 非司机则为nil，前端忽略即可
	}, nil
}

// BatchUpdateStatus  批量更新司机在线状态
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
		Code:         0,
		Message:      "success",
		UpdatedCount: rowsAffected,
	}, nil
}

// DispatcherLogin 调度员登录
func (s *PersonnelService) DispatcherLogin(ctx context.Context, req *pbp.DispatcherLoginReq) (*pbp.DispatcherLoginResp, error) {

	if req.Username == "" || req.Password == "" {
		return nil, errors.New("用户名或密码不能为空")
	}

	// 根据手机号查找人员
	p, err := s.dao.GetPersonnelByPhone(req.Username)
	if err != nil {
		return nil, errors.New("用户名错误")
	}

	// 密码校验
	if p.Password != pkg.MD5(req.Password) {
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
	token, err := pkg.TokenHandler(strconv.FormatInt(int64(p.ID), 10))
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
