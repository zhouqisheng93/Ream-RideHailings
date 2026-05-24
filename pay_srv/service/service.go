package service

import (
	"context"

	pba "taxi25k/common/proto/pay"
)

// 定义空接口
type Service struct {
	pba.UnimplementedPayServer
}

// 实现方法
func (s *Service) PayAdd(ctx context.Context, r *pba.PayAddReq) (*pba.PayAddResp, error) {

	return &pba.PayAddResp{}, nil
}
