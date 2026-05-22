package service

import (
	"context"

	pb "taxi25k/common/proto/user"
)

// 定义空接口
type Service struct {
	pb.UnimplementedUserServer
}

// 实现方法
func (s *Service) Sms(ctx context.Context, r *pb.SmsReq) (*pb.SmsResp, error) {

	return &pb.SmsResp{
		Code: "",
	}, nil
}
