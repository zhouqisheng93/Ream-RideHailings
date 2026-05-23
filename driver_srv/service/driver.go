package service

import (
	"context"

	pbd "taxi25k/common/proto/driver"
)

// 定义空接口
type Service struct {
	pbd.UnimplementedDriverServer
}

// 实现方法
func (s *Service) DriverAdd(ctx context.Context, r *pbd.DriverAddReq) (*pbd.DriverAddResp, error) {

	return &pbd.DriverAddResp{
		Id: 1,
	}, nil
}
