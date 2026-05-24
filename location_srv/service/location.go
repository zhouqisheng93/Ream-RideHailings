package service

import (
	"context"

	pbl "taxi25k/common/proto/location"
)

// 定义空接口
type Service struct {
	pbl.UnimplementedLocationServer
}

// 实现方法
func (s *Service) LocationAdd(ctx context.Context, r *pbl.LocationReq) (*pbl.LocationResp, error) {

	return &pbl.LocationResp{}, nil
}
