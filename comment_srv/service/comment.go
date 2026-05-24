package service

import (
	"context"
	pbc "taxi25k/common/proto/comment"
)

type Service struct {
	pbc.UnimplementedCommentServer
}

// 实现方法
func (s *Service) CommentAdd(ctx context.Context, r *pbc.CommentAddReq) (*pbc.CommentAddResp, error) {

	return &pbc.CommentAddResp{}, nil
}
