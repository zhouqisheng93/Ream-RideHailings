package service

import (
	"context"
	"taxi25k/common/pkg"
	pbs "taxi25k/common/proto/map"
)

type Service struct {
	pbs.UnimplementedMapServer
	Amap *pkg.AmapClient // 高德地图客户端
}

func NewMapService(amapClient *pkg.AmapClient) *Service {
	return &Service{Amap: amapClient}
}

func (s *Service) RoutePlan(ctx context.Context, req *pbs.RoutePlanReq) (*pbs.RoutePlanResp, error) {
	distance, duration, err := s.Amap.RoutePlan(ctx, req.Origin, req.Destination)
	if err != nil {
		return nil, err
	}

	return &pbs.RoutePlanResp{
		Distance: int32(distance),
		Duration: int32(duration),
	}, nil
}
