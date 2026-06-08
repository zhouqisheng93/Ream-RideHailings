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
	"taxi25k/common/pkg/consts"
	pb "taxi25k/common/proto/user"
	"taxi25k/user-srv/dao"
	"time"

	"gorm.io/gorm"
)

var (
	ErrSystemBusy       = errors.New("系统繁忙,请稍后再试")
	ErrSmsLimitExceeded = errors.New("一分钟之内只能发送三次")
	ErrPhoneExists      = errors.New("该手机号绑定的用户已经注册过了")
	ErrSmsCodeWrong     = errors.New("短信验证码错误")
	ErrRegisterFailed   = errors.New("用户注册失败")
	ErrCouponFailed     = errors.New("优惠卷领取失败")
	ErrPhoneQueryFailed = errors.New("手机号查询失败")
	ErrUserNotFound     = errors.New("用户不存在")
	ErrPasswordWrong    = errors.New("密码错误")
	ErrUserQueryFailed  = errors.New("用户查询失败")
	ErrUserUpdateFailed = errors.New("用户完善信息失败")
	ErrQueryFailed      = errors.New("查询失败")
	ErrRealNameFailed   = errors.New("实名注册失败")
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

// Sms 发送短信验证码业务
// Tags Sms
// @summary 向指定手机号发送短信验证码（含频率限制）
// @parameter 短信发送请求参数（包含手机号）
// @produce 短信发送响应（验证码）
// @return error 业务错误信息（系统繁忙/一分钟内发送超限/短信发送失败）
func (s *Service) Sms(ctx context.Context, r *pb.SmsReq) (*pb.SmsResp, error) {
	key := "sms:" + r.Phone
	keys := "dx:" + r.Phone
	code := rand.Intn(9000) + 1000
	count, err := config.RDB.Incr(config.Ctx, keys).Result()
	if err != nil {
		return nil, ErrSystemBusy
	}
	if count == 1 {
		config.RDB.Expire(config.Ctx, keys, time.Minute)
	}
	if count > 3 {
		return nil, ErrSmsLimitExceeded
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

// Register 用户注册业务
// Tags Register
// @summary 用户手机号注册（校验验证码、创建用户）
// @parameter 用户注册请求参数（包含手机号、验证码、密码）
// @produce 用户注册响应（用户ID）
// @return error 业务错误信息（系统繁忙/手机号已注册/短信验证码错误/用户注册失败）
func (s *Service) Register(ctx context.Context, r *pb.RegisterReq) (*pb.RegisterResp, error) {
	exists, err := s.getUserDAO().IsPhoneExists(r.Phone)
	if err != nil {
		return nil, ErrSystemBusy
	}
	if exists {
		return nil, ErrPhoneExists
	}
	key := "sms:" + r.Phone
	code, _ := config.RDB.Get(config.Ctx, key).Result()
	if code != r.Code {
		return nil, ErrSmsCodeWrong
	}

	tx := config.DB.Begin()

	if tx.Error != nil {
		return nil, fmt.Errorf("事务开启失败: %w", err)
	}

	defer func() {
		if rec := recover(); rec != nil {
			tx.Rollback()
			panic(rec)
		} else if tx.Error != nil {
			tx.Rollback()
		}
	}()

	data := models.User{
		Phone:    r.Phone,
		Password: pkg.MD5(r.Password),
		Status:   1,
	}
	err = s.getUserDAO().CreateUser(&data)
	if err != nil {
		tx.Rollback()
		return nil, ErrRegisterFailed
	}

	now := time.Now()
	couponRecord := models.CouponRecord{
		UserID:         int(data.ID),
		TimeLocationID: 2,
		ObtainTime:     now,
		ExpireTime:     now.Add(time.Hour * 24 * 7),
		SourceType:     1,
	}

	if err = couponRecord.AddCouponRecord(tx); err != nil {
		tx.Rollback()
		return nil, ErrCouponFailed
	}

	if err = tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("事务提交失败: %v", err)
	}

	return &pb.RegisterResp{Id: int64(data.ID)}, nil
}

// Login 用户登录业务
// Tags Login
// @summary 用户登录（支持密码登录/验证码登录）
// @parameter 用户登录请求参数（包含手机号、登录类型、密码或验证码）
// @produce 用户登录响应（用户ID）
// @return error 业务错误信息（手机号查询失败/用户不存在/密码错误/短信验证码错误）
func (s *Service) Login(ctx context.Context, r *pb.LoginReq) (*pb.LoginResp, error) {
	user, err := s.getUserDAO().FindUserByPhone(r.Phone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			user = &models.User{}
		} else {
			return nil, ErrPhoneQueryFailed
		}
	}
	if r.Type == 1 {
		if user.ID == 0 {
			return nil, ErrUserNotFound
		}
		if user.Password != pkg.MD5(r.Password) {
			return nil, ErrPasswordWrong
		}
	} else {
		key := "sms:" + r.Phone
		code, _ := config.RDB.Get(config.Ctx, key).Result()
		if code != r.Code {
			return nil, ErrSmsCodeWrong
		}
		if user.Password != pkg.MD5(r.Password) {
			return nil, ErrPasswordWrong
		}
	}
	return &pb.LoginResp{Id: int64(user.ID)}, nil
}

// UserUp 用户信息完善/更新业务
// Tags UserUp
// @summary 完善或更新用户个人信息（昵称、头像、身份证等）
// @parameter 用户信息更新请求参数（包含用户ID、昵称、头像、身份证号、实名状态）
// @produce 用户信息更新响应（更新结果）
// @return error 业务错误信息（用户查询失败/用户不存在/用户完善信息失败）
func (s *Service) UserUp(ctx context.Context, r *pb.UserUpReq) (*pb.UserUpResp, error) {
	user, err := s.getUserDAO().FindUserByID(r.Id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			user = &models.User{}
		} else {
			return nil, ErrUserQueryFailed
		}
	}
	if user.ID == 0 {
		return nil, ErrUserNotFound
	}
	user.NickName = r.NickName
	user.IsName = r.IsName
	user.Avatar = r.Avatar
	user.IdCard = r.IdCard

	err = s.getUserDAO().UpdateUser(user)
	if err != nil {
		return nil, ErrUserUpdateFailed
	}
	return &pb.UserUpResp{Success: true}, nil
}

// UserSearch 用户搜索/查询业务
// Tags UserSearch
// @summary 根据条件搜索查询用户列表
// @parameter 用户搜索请求参数（包含搜索条件、分页参数）
// @produce 用户搜索结果响应（用户信息列表）
// @return error 业务错误信息（查询失败）

func (s *Service) UserSearch(ctx context.Context, r *pb.UserSearchReq) (*pb.UserSearchResp, error) {
	list, err := s.getUserDAO().SearchUsers(r)
	if err != nil {
		return nil, ErrQueryFailed
	}
	userdata := make([]*pb.UserSearchData, 0, len(list))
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

// RealNameRegister 用户实名注册业务
// Tags RealNameRegister
// yxy 5-30
// @summary 用户实名注册（调用第三方接口校验姓名+身份证号、更新实名信息）
// @parameter 实名注册请求参数（包含用户ID、真实姓名、身份证号）
// @produce 实名注册响应（注册结果及消息）
// @return error 业务错误信息（用户查询失败/用户不存在/姓名不能为空/身份证号格式错误/第三方认证失败/实名注册失败）
func (s *Service) RealNameRegister(ctx context.Context, r *pb.RealNameRegisterReq) (*pb.RealNameRegisterResp, error) {
	// 1. 校验真实姓名
	if r.IsName == "" {
		return &pb.RealNameRegisterResp{Success: false, Message: "真实姓名不能为空"}, nil
	}
	// 2. 校验身份证号格式（18位，末位可为X/x）
	if !validateIdCard(r.IdCard) {
		return &pb.RealNameRegisterResp{Success: false, Message: "身份证号格式错误，请输入18位有效身份证号"}, nil
	}
	// 3. 查找用户是否存在
	user, err := s.getUserDAO().FindUserByID(r.UserId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &pb.RealNameRegisterResp{Success: false, Message: "用户不存在"}, nil
		}
		return nil, ErrUserQueryFailed
	}
	if user.ID == 0 {
		return &pb.RealNameRegisterResp{Success: false, Message: "用户不存在"}, nil
	}
	// 4. 调用第三方实名认证接口校验姓名+身份证号
	cfg := config.ConfigData.RealName
	if cfg.AppCode != "" || cfg.AppKey != "" {
		verifier := pkg.NewRealNameVerifier(pkg.RealNameConfig{
			AppCode: cfg.AppCode,
			AppKey:  cfg.AppKey,
			AppSec:  cfg.AppSec,
			BaseURL: cfg.BaseURL,
		})
		ok, err := verifier.Verify(r.IsName, r.IdCard)
		if err != nil {
			return nil, fmt.Errorf("实名认证服务调用失败: %w", err)
		}
		if !ok {
			return &pb.RealNameRegisterResp{Success: false, Message: "身份信息校验失败，姓名与身份证号不匹配"}, nil
		}
	}
	// 5. 更新实名信息
	user.IsName = r.IsName
	user.IdCard = r.IdCard

	err = s.getUserDAO().UpdateUser(user)
	if err != nil {
		return nil, ErrRealNameFailed
	}
	return &pb.RealNameRegisterResp{Success: true, Message: "实名注册成功"}, nil
}

// validateIdCard 校验身份证号格式（简单校验：18位，末位可为X/x）
func validateIdCard(idCard string) bool {
	if len(idCard) != 18 {
		return false
	}
	for i := 0; i < 17; i++ {
		c := idCard[i]
		if c < '0' || c > '9' {
			return false
		}
	}
	last := idCard[17]
	return (last >= '0' && last <= '9') || last == 'X' || last == 'x'
}

// EmergencyContact 紧急救援
// 支持联系客服和一键报警，记录安全事件到数据库
// yxy 6-1
func (s *Service) EmergencyContact(ctx context.Context, r *pb.EmergencyContactReq) (*pb.EmergencyContactResp, error) {
	if r.UserId <= 0 {
		return &pb.EmergencyContactResp{Success: false, Message: "用户ID不能为空"}, nil
	}
	if r.EmergencyType != 1 && r.EmergencyType != 2 {
		return &pb.EmergencyContactResp{Success: false, Message: "紧急事件类型无效（1-联系客服, 2-一键报警）"}, nil
	}

	// 记录安全事件到数据库
	event := &models.SafetyEvent{
		UserID:      uint(r.UserId),
		OrderNo:     r.OrderNo,
		EventType:   int(r.EmergencyType),
		Latitude:    r.Latitude,
		Longitude:   r.Longitude,
		Status:      consts.SafetyEventStatusPending,
		Description: "",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 根据事件类型设置描述和紧急联系电话
	var emergencyPhone string
	if r.EmergencyType == 1 {
		emergencyPhone = "400-123-4567"
		event.Description = "用户联系客服"
		if err := config.DB.Create(event).Error; err != nil {
			return &pb.EmergencyContactResp{Success: false, Message: "记录安全事件失败"}, nil
		}
		return &pb.EmergencyContactResp{
			Success:        true,
			Message:        "已收到您的求助信息，客服人员将尽快与您联系，请保持手机畅通。",
			EmergencyPhone: emergencyPhone,
		}, nil
	}
	emergencyPhone = "110"
	event.Description = "用户一键报警"
	if err := config.DB.Create(event).Error; err != nil {
		return &pb.EmergencyContactResp{Success: false, Message: "记录安全事件失败"}, nil
	}
	return &pb.EmergencyContactResp{
		Success:        true,
		Message:        "已向警方发送求助信号，请保持冷静，注意自身安全。如情况紧急请直接拨打110。",
		EmergencyPhone: emergencyPhone,
	}, nil
}

// TripShare 行程分享
// 获取当前行程的司机信息和车辆信息用于分享给亲友
// yxy 6-1
func (s *Service) TripShare(ctx context.Context, r *pb.TripShareReq) (*pb.TripShareResp, error) {
	if r.UserId <= 0 {
		return &pb.TripShareResp{Success: false, Message: "用户ID不能为空"}, nil
	}
	if r.OrderNo == "" {
		return &pb.TripShareResp{Success: false, Message: "订单号不能为空"}, nil
	}

	// 1. 查询订单信息
	var order models.Order
	if err := config.DB.Where("order_no = ? AND user_id = ?", r.OrderNo, r.UserId).First(&order).Error; err != nil {
		return &pb.TripShareResp{Success: false, Message: "订单不存在或不属于当前用户"}, nil
	}

	// 订单必须有司机接单才能分享
	if order.DriverId <= 0 {
		return &pb.TripShareResp{Success: false, Message: "当前行程尚无司机接单，暂无法分享"}, nil
	}

	// 2. 查询司机信息
	var driver models.Driver
	if err := config.DB.Where("id = ?", order.DriverId).First(&driver).Error; err != nil {
		return &pb.TripShareResp{Success: false, Message: "司机信息查询失败"}, nil
	}

	// 3. 查询车辆信息
	var car models.Car
	carInfo := &pb.TripShareResp{}
	if order.CarId > 0 {
		if err := config.DB.Where("id = ?", order.CarId).First(&car).Error; err == nil {
			carInfo.PlateNo = car.PlateNo
			carInfo.CarBrand = car.CarBrand
			carInfo.CarModel = car.CarModel
			carInfo.CarColor = car.CarColor
		}
	}

	// 4. 模拟生成分享链接
	shareURL := fmt.Sprintf("https://taxi25k.com/share?order_no=%s", r.OrderNo)

	return &pb.TripShareResp{
		Success:     true,
		Message:     "获取行程信息成功",
		DriverName:  driver.Name,
		DriverPhone: driver.Phone,
		PlateNo:     carInfo.PlateNo,
		CarBrand:    carInfo.CarBrand,
		CarModel:    carInfo.CarModel,
		CarColor:    carInfo.CarColor,
		Latitude:    driver.CurrentLat,
		Longitude:   driver.CurrentLng,
		ShareUrl:    shareURL,
	}, nil
}
