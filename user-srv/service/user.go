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
	pb "taxi25k/common/proto/user"
	"taxi25k/user-srv/dao"
	"time"

	"gorm.io/gorm"
)

// 定义空接口
type Service struct {
	pb.UnimplementedUserServer
	userDAO *dao.UserDAO
}

// getUserDAO 懒加载获取 UserDAO 实例
func (s *Service) getUserDAO() *dao.UserDAO {
	if s.userDAO == nil {
		s.userDAO = dao.NewUserDAO(config.DB)
	}
	return s.userDAO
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
	exists, err := s.getUserDAO().IsPhoneExists(r.Phone)
	if err != nil {
		return nil, errors.New("系统繁忙,请稍后再试")
	}
	if exists {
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
	err = s.getUserDAO().CreateUser(&data)
	if err != nil {
		return nil, errors.New("用户注册失败")
	}
	return &pb.RegisterResp{Id: int64(data.ID)}, nil
}
func (s *Service) Login(ctx context.Context, r *pb.LoginReq) (*pb.LoginResp, error) {
	user, err := s.getUserDAO().FindUserByPhone(r.Phone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			user = &models.User{}
		} else {
			return nil, errors.New("手机号查询失败")
		}
	}
	if r.Type == 1 {
		if user.ID == 0 {
			return nil, errors.New("用户不存在")
		}
		if user.Password != pkg.MD5(r.Password) {
			return nil, errors.New("密码错误")
		}
	} else {
		key := fmt.Sprintf("sms:%v", r.Phone)
		code, _ := config.RDB.Get(config.Ctx, key).Result()
		if code != r.Code {
			return nil, errors.New("短信验证码错误")
		}
		if user.Password != pkg.MD5(r.Password) {
			return nil, errors.New("密码错误")
		}
	}
	return &pb.LoginResp{Id: int64(user.ID)}, nil
}
func (s *Service) UserUp(ctx context.Context, r *pb.UserUpReq) (*pb.UserUpResp, error) {
	user, err := s.getUserDAO().FindUserByID(r.Id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			user = &models.User{}
		} else {
			return nil, errors.New("用户查询失败")
		}
	}
	if user.ID == 0 {
		return nil, errors.New("用户不存在")
	}
	user.NickName = r.NickName
	user.IsName = r.IsName
	user.Avatar = r.Avatar
	user.IdCard = r.IdCard

	err = s.getUserDAO().UpdateUser(user)
	if err != nil {
		return nil, errors.New("用户完善信息失败")
	}
	return &pb.UserUpResp{Success: true}, nil
}

func (s *Service) UserSearch(ctx context.Context, r *pb.UserSearchReq) (*pb.UserSearchResp, error) {
	list, err := s.getUserDAO().SearchUsers(r)
	if err != nil {
		return nil, errors.New("查询失败")
	}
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
