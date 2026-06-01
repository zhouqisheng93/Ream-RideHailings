package service

import (
	"context"
	"taxi25k/common/config"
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
		return &pbp.ListDriversResp{Code: 500, Message: "查询司机列表失败"}, nil
	}

	// 1. 收集所有人员ID
	var ids []uint
	for _, p := range list {
		ids = append(ids, p.ID)
	}

	// 2. 调用新DAO方法批量查询司机详情map（修复参数不匹配、map不存在爆红）
	_, err = s.dao.GetDriverDetailsByPersonnelIDs(ids)
	if err != nil {
		return &pbp.ListDriversResp{Code: 500, Message: "查询司机扩展信息失败"}, nil
	}

	var items []*pbp.DriverItem
	for _, p := range list {
		item := &pbp.DriverItem{
			Id:           int64(p.ID),
			Name:         p.Name,
			Phone:        p.Phone,
			Score:        5.0, // 默认分数
			RegisterTime: p.CreatedAt.Format(time.RFC3339),
		}
		//// 3. 从map取出当前司机扩展信息，修复de !=0爆红
		//if de, ok := driverMap[p.ID]; ok {
		//	item.DriverType = de.DriverType
		//	item.OnlineStatus = de.OnlineStatus
		//	item.Score = de.Score
		//}
		items = append(items, item)
	}

	return &pbp.ListDriversResp{
		Code:    200,
		Message: "列表查询成功",
		List:    items,
		Total:   total,
	}, nil
}
