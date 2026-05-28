package service

import (
	pm "taxi25k/common/proto/msg"
)

type Service struct {
	pm.UnimplementedStreamGreeterServer
}
