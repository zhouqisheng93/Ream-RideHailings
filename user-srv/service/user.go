package service

import (
	"context"

	pbu "taxi25k/common/proto/user"
)

// 定义空接口
type Service struct {
	pbu.UnimplementedUserServer
}

// 实现方法
func (s *Service) Sms(ctx context.Context, r *pbu.SmsReq) (*pbu.SmsResp, error) {

	return &pbu.SmsResp{
		Code: "",
	}, nil
}
