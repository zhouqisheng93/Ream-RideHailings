package service

import (
	"context"
	pbm "taxi25k/common/proto/msg"
)

// 定义空接口
type Service struct {
	pbm.UnimplementedMsgServer
}

// 实现方法
func (s *Service) MsgAdd(ctx context.Context, r *pbm.MsgAddReq) (*pbm.MsgAddResp, error) {

	return &pbm.MsgAddResp{}, nil
}
