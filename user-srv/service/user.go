package service

import (
	"context"
	"errors"
	"fmt"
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

	//res, err := pkg.Sms(r.Phone, strconv.Itoa(code))
	//if err != nil || res.Code != 2 {
	//	config.RDB.Decr(config.Ctx,keys)
	//	return nil, errors.New("短信发送失败")
	//}
	config.RDB.Set(config.Ctx, key, code, time.Minute*5)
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
		Password: pkg.MD5(r.Password),
		NickName: "",
		Avatar:   "",
		IdCard:   "",
		IsName:   "",
		Status:   1,
	}
	err := data.Creatadd(config.DB)
	if err != nil {
		return nil, errors.New("用户注册失败")
	}
	return &pb.RegisterResp{Id: int64(data.ID)}, nil
}
func (s *Service) Login(ctx context.Context, r *pb.LoginReq) (*pb.LoginResp, error) {
	var usermodel models.User
	err := usermodel.FIndphone(config.DB, r.Phone)
	if err != nil {
		return nil, errors.New("手机号查询失败")
	}
	if r.Type == 1 {

		if usermodel.ID == 0 {
			return nil, errors.New("用户不存在")
		}
		if usermodel.Password != pkg.MD5(r.Password) {
			return nil, errors.New("密码错误")
		}
	} else {
		key := fmt.Sprintf("sms:%v", r.Phone)
		code, _ := config.RDB.Get(config.Ctx, key).Result()
		if code != r.Code {
			return nil, errors.New("短信验证码错误")
		}
		if usermodel.Password != pkg.MD5(r.Password) {
			return nil, errors.New("密码错误")
		}
	}
	return &pb.LoginResp{Id: int64(usermodel.ID)}, nil

}
func (s *Service) UserUp(ctx context.Context, r *pb.UserUpReq) (*pb.UserUpResp, error) {
	var usermodel models.User
	err := usermodel.FIndid(config.DB, r.Id)
	if err != nil {
		return nil, errors.New(
			"用户查询失败")
	}
	if usermodel.ID == 0 {
		return nil, errors.New("用户不存在")
	}
	usermodel.NickName = r.NickName
	usermodel.IsName = r.IsName
	usermodel.Avatar = r.Avatar
	usermodel.IdCard = r.IdCard

	err = usermodel.Updates(config.DB)
	if err != nil {
		return nil, errors.New("用户完善信息失败")
	}
	return &pb.UserUpResp{Success: true}, nil
}
func (s *Service) UserSearch(ctx context.Context, r *pb.UserSearchReq) (*pb.UserSearchResp, error) {
	var usermodel models.User
	list := usermodel.Search(config.DB, r)
	var userdata []*pb.UserSearchData
	for _, v := range list {
		data := &pb.UserSearchData{
			Id:       int64(v.ID),
			NickName: v.NickName,
			Avatar:   v.Avatar,
			IdCard:   v.IdCard,
			IsName:   v.IsName,
			Status:   int64(v.Status),
		}
		userdata = append(userdata, data)
	}
	return &pb.UserSearchResp{List: userdata}, nil
}
