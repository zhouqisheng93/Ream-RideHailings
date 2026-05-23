package service

import (
	"context"

	pbo "taxi25k/common/proto/order"
)

// 定义空接口
type Service struct {
	pbo.UnimplementedOrderServer
}

// 实现方法
func (s *Service) OrderAdd(ctx context.Context, r *pbo.OrderAddReq) (*pbo.OrderAddResp, error) {

	return &pbo.OrderAddResp{
		Url: "",
	}, nil
}
