package service

import (
	"context"

	"taxi25k/common/pkg"
	pbs "taxi25k/common/proto/map"
)

// Service 地图服务 gRPC 实现
type Service struct {
	pbs.UnimplementedMapServer
	Amap     *pkg.AmapClient // 高德地图客户端
	RouteBiz *RouteBusiness  // 路线规划业务层
}

func NewMapService(amapClient *pkg.AmapClient) *Service {
	return &Service{
		Amap:     amapClient,
		RouteBiz: NewRouteBusiness(amapClient),
	}
}

func (s *Service) RoutePlan(ctx context.Context, req *pbs.RoutePlanReq) (*pbs.RoutePlanResp, error) {
	return s.RouteBiz.PlanRoute(ctx, req)
}

// DistanceMeasure 批量距离测量（司机匹配）
func (s *Service) DistanceMeasure(ctx context.Context, req *pbs.DistanceMeasureReq) (*pbs.DistanceMeasureResp, error) {
	return s.RouteBiz.MeasureDistance(ctx, req)
}

// AroundSearch 周边POI搜索
func (s *Service) AroundSearch(ctx context.Context, req *pbs.AroundSearchReq) (*pbs.AroundSearchResp, error) {
	return s.RouteBiz.AroundSearch(ctx, req)
}
