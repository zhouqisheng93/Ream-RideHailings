package service

import (
	"context"

	pbp "taxi25k/common/proto/price"
)

// 定义空接口
type Service struct {
	pbp.UnimplementedPriceServer
}

// 实现方法
func (s *Service) PriceAdd(ctx context.Context, r *pbp.PriceAddRep) (*pbp.PriceAddResp, error) {

	return &pbp.PriceAddResp{}, nil
}
