package service

import (
	"context"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"math/rand"
	"strconv"
	"taxi25k/common/config"
	"taxi25k/common/models"
	"taxi25k/common/pkg"
	"time"

	pb "taxi25k/common/proto/user"
)

// 定义空接口
type Service struct {
	pb.UnimplementedUserServer
}

// 实现方法
func (s *Service) Sms(ctx context.Context, r *pb.SmsReq) (*pb.SmsResp, error) {
	key := fmt.Sprintf("sms:%v", r.Phone)
	keys := fmt.Sprintf("dx:%v", r.Phone)
	code := rand.Intn(9000) + 1000
	count, err := config.RDB.Incr(config.Ctx, keys).Result()
	if err != nil {
		return nil, errors.New("系统繁忙,请稍后再试")
	}
	if count == 1 {
		config.RDB.Expire(config.Ctx, keys, time.Minute)
	}
	if count > 3 {
		return nil, errors.New("一分钟之内只能发送三次")
	}
	config.RDB.Set(config.Ctx, key, code, time.Minute*5)
	res, err := pkg.Sms(r.Phone, strconv.Itoa(code))
	if err != nil || res.Code != 2 {
		return nil, errors.New("短信发送失败")
	}
	return &pb.SmsResp{
		Code: strconv.Itoa(code),
	}, nil
}
func (s *Service) Register(ctx context.Context, r *pb.RegisterReq) (*pb.RegisterResp, error) {
	var usermodel models.User
	config.DB.Where("?=?", r.Where, r.Phone).Find(&usermodel)
	if usermodel.ID > 0 {
		return nil, errors.New("该手机号绑定的用户已经注册过了")
	}
	key := fmt.Sprintf("sms:%v", r.Phone)
	code, _ := config.RDB.Get(config.Ctx, key).Result()
	if code != r.Code {
		return nil, errors.New("短信验证码错误")
	}
	data := models.User{
		Phone:    r.Phone,
		Password: pkg.Md5(r.Password),
		NickName: "",
		Avatar:   "",
		GenDer:   "",
		IdCard:   "",
		IsName:   "",
		Status:   0,
	}
}
