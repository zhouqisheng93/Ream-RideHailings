package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"taxi25k/common/config"
	"taxi25k/common/models"
	pb "taxi25k/common/proto/user"
)

// preSetSmsCode 在 Redis 中预设短信验证码
func preSetSmsCode(phone, code string) {
	key := fmt.Sprintf("sms:%v", phone)
	config.RDB.Set(config.Ctx, key, code, time.Minute*5)
}

// cleanSmsCode 清理 Redis 中的短信验证码
func cleanSmsCode(phone string) {
	key := fmt.Sprintf("sms:%v", phone)
	config.RDB.Del(config.Ctx, key)
}

// cleanUser 清理测试用户
func cleanUser(phone string) {
	config.DB.Where("phone = ?", phone).Delete(&models.User{})
}

// ======================== Register 测试 ========================

func TestRegister_Success(t *testing.T) {
	defer cleanUser("13800138001")
	defer cleanSmsCode("13800138001")

	// 预设短信验证码
	preSetSmsCode("13800138001", "123456")

	s := &Service{}
	resp, err := s.Register(context.Background(), &pb.RegisterReq{
		Phone:    "13800138001",
		Code:     "123456",
		Password: "mypassword",
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if resp.Id == 0 {
		t.Fatal("expected non-zero user ID")
	}

	// 验证数据入库
	var user models.User
	if err := config.DB.First(&user, resp.Id).Error; err != nil {
		t.Fatalf("user not found in db: %v", err)
	}
	if user.Phone != "13800138001" {
		t.Fatalf("expected phone=13800138001, got %s", user.Phone)
	}
}

func TestRegister_PhoneAlreadyExists(t *testing.T) {
	defer cleanUser("13800138001")

	// 先插入一个已注册用户
	config.DB.Create(&models.User{Phone: "13800138001", Password: "oldpass"})

	s := &Service{}
	_, err := s.Register(context.Background(), &pb.RegisterReq{
		Phone:    "13800138001",
		Code:     "123456",
		Password: "newpass",
	})
	if err == nil {
		t.Fatal("expected error for duplicate phone")
	}
	if err.Error() != "该手机号绑定的用户已经注册过了" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRegister_SmsCodeMismatch(t *testing.T) {
	defer cleanSmsCode("13800138001")

	preSetSmsCode("13800138001", "654321")

	s := &Service{}
	_, err := s.Register(context.Background(), &pb.RegisterReq{
		Phone:    "13800138001",
		Code:     "123456", // 与预设的 654321 不匹配
		Password: "mypassword",
	})
	if err == nil {
		t.Fatal("expected error for wrong sms code")
	}
	if err.Error() != "短信验证码错误" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRegister_SmsCodeNotSet(t *testing.T) {
	// 不预设验证码，Redis 返回空字符串
	s := &Service{}
	_, err := s.Register(context.Background(), &pb.RegisterReq{
		Phone:    "13800138001",
		Code:     "123456",
		Password: "mypassword",
	})
	if err == nil {
		t.Fatal("expected error for missing sms code")
	}
	if err.Error() != "短信验证码错误" {
		t.Fatalf("unexpected error: %v", err)
	}
}

// ======================== Login 测试 ========================

func TestLogin_Password_Success(t *testing.T) {
	defer cleanUser("13800138001")

	password := "testpass123"
	config.DB.Create(&models.User{Phone: "13800138001", Password: password, Status: 1})

	s := &Service{}
	resp, err := s.Login(context.Background(), &pb.LoginReq{
		Phone:    "13800138001",
		Type:     1, // 密码登录
		Password: password,
	})
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if resp.Id == 0 {
		t.Fatal("expected non-zero user ID")
	}
}

func TestLogin_Password_UserNotFound(t *testing.T) {
	s := &Service{}
	_, err := s.Login(context.Background(), &pb.LoginReq{
		Phone:    "13800138001",
		Type:     1,
		Password: "anypass",
	})
	if err == nil {
		t.Fatal("expected error for non-existent user")
	}
	if err.Error() != "用户不存在" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLogin_Password_WrongPassword(t *testing.T) {
	defer cleanUser("13800138001")

	config.DB.Create(&models.User{Phone: "13800138001", Password: "correctpass", Status: 1})

	s := &Service{}
	_, err := s.Login(context.Background(), &pb.LoginReq{
		Phone:    "13800138001",
		Type:     1,
		Password: "wrongpass",
	})
	if err == nil {
		t.Fatal("expected error for wrong password")
	}
	if err.Error() != "密码错误" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLogin_SmsCode_Success(t *testing.T) {
	defer cleanUser("13800138001")
	defer cleanSmsCode("13800138001")

	password := "testpass123"
	config.DB.Create(&models.User{Phone: "13800138001", Password: password, Status: 1})
	preSetSmsCode("13800138001", "888888")

	s := &Service{}
	resp, err := s.Login(context.Background(), &pb.LoginReq{
		Phone:    "13800138001",
		Type:     2, // 验证码登录
		Code:     "888888",
		Password: password,
	})
	if err != nil {
		t.Fatalf("Login (sms) failed: %v", err)
	}
	if resp.Id == 0 {
		t.Fatal("expected non-zero user ID")
	}
}

func TestLogin_SmsCode_WrongCode(t *testing.T) {
	defer cleanUser("13800138001")
	defer cleanSmsCode("13800138001")

	config.DB.Create(&models.User{Phone: "13800138001", Password: "pass123", Status: 1})
	preSetSmsCode("13800138001", "999999")

	s := &Service{}
	_, err := s.Login(context.Background(), &pb.LoginReq{
		Phone:    "13800138001",
		Type:     2,
		Code:     "111111", // 错误验证码
		Password: "pass123",
	})
	if err == nil {
		t.Fatal("expected error for wrong sms code")
	}
	if err.Error() != "短信验证码错误" {
		t.Fatalf("unexpected error: %v", err)
	}
}

// ======================== UserUp 测试 ========================

func TestUserUp_Success(t *testing.T) {
	defer cleanUser("userup_test")

	user := &models.User{Phone: "userup_test", Status: 1}
	config.DB.Create(user)

	s := &Service{}
	resp, err := s.UserUp(context.Background(), &pb.UserUpReq{
		Id:       int64(user.ID),
		NickName: "测试昵称",
		IsName:   "张三",
		Avatar:   "http://example.com/avatar.jpg",
		IdCard:   "110105199001011234",
	})
	if err != nil {
		t.Fatalf("UserUp failed: %v", err)
	}
	if !resp.Success {
		t.Fatal("expected success=true")
	}

	var updated models.User
	config.DB.First(&updated, user.ID)
	if updated.NickName != "测试昵称" {
		t.Fatalf("expected nick_name='测试昵称', got '%s'", updated.NickName)
	}
}

func TestUserUp_UserNotFound(t *testing.T) {
	s := &Service{}
	_, err := s.UserUp(context.Background(), &pb.UserUpReq{
		Id:       99999999,
		NickName: "昵称",
	})
	if err == nil {
		t.Fatal("expected error for non-existent user")
	}
	if err.Error() != "用户不存在" {
		t.Fatalf("unexpected error: %v", err)
	}
}

// ======================== RealNameRegister 测试 ========================

func TestRealNameRegister_EmptyName(t *testing.T) {
	s := &Service{}
	resp, err := s.RealNameRegister(context.Background(), &pb.RealNameRegisterReq{
		UserId: 1,
		IsName: "",
		IdCard: "110105199001011234",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Success {
		t.Fatal("expected success=false for empty name")
	}
	if resp.Message != "真实姓名不能为空" {
		t.Fatalf("unexpected message: %s", resp.Message)
	}
}

func TestRealNameRegister_InvalidIdCard(t *testing.T) {
	s := &Service{}
	resp, err := s.RealNameRegister(context.Background(), &pb.RealNameRegisterReq{
		UserId: 1,
		IsName: "张三",
		IdCard: "12345",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Success {
		t.Fatal("expected success=false for invalid id card")
	}
	if resp.Message != "身份证号格式错误，请输入18位有效身份证号" {
		t.Fatalf("unexpected message: %s", resp.Message)
	}
}

func TestRealNameRegister_UserNotFound(t *testing.T) {
	s := &Service{}
	resp, err := s.RealNameRegister(context.Background(), &pb.RealNameRegisterReq{
		UserId: 1,
		IsName: "张三",
		IdCard: "110105199001011234",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Success {
		t.Fatal("expected success=false for non-existent user")
	}
	if resp.Message != "用户不存在" {
		t.Fatalf("unexpected message: %s", resp.Message)
	}
}

func TestRealNameRegister_Success(t *testing.T) {
	defer cleanUser("realname_test")

	user := &models.User{Phone: "realname_test", Status: 1}
	config.DB.Create(user)

	s := &Service{}
	resp, err := s.RealNameRegister(context.Background(), &pb.RealNameRegisterReq{
		UserId: int64(user.ID),
		IsName: "张三",
		IdCard: "110105199001011234",
	})
	if err != nil {
		t.Fatalf("RealNameRegister failed: %v", err)
	}
	if !resp.Success {
		t.Fatalf("expected success=true, got message: %s", resp.Message)
	}
	if resp.Message != "实名注册成功" {
		t.Fatalf("unexpected message: %s", resp.Message)
	}

	var updated models.User
	config.DB.First(&updated, user.ID)
	if updated.IsName != "张三" {
		t.Fatalf("expected is_name='张三', got '%s'", updated.IsName)
	}
}

// ======================== validateIdCard 测试（纯函数，无需数据库） ========================

func TestValidateIdCard_Valid(t *testing.T) {
	if !validateIdCard("110105199001011234") {
		t.Fatal("expected true for valid 18-digit id card")
	}
	if !validateIdCard("11010519900101123X") {
		t.Fatal("expected true for valid id card with X")
	}
	if !validateIdCard("11010519900101123x") {
		t.Fatal("expected true for valid id card with x")
	}
}

func TestValidateIdCard_InvalidLength(t *testing.T) {
	if validateIdCard("12345") {
		t.Fatal("expected false for too short")
	}
	if validateIdCard("11010519900101123456") {
		t.Fatal("expected false for too long")
	}
	if validateIdCard("") {
		t.Fatal("expected false for empty")
	}
}

func TestValidateIdCard_InvalidCharInFirst17(t *testing.T) {
	if validateIdCard("11010519900101123a") {
		t.Fatal("expected false for letter in first 17 chars")
	}
	if validateIdCard("11010519900101a234") {
		t.Fatal("expected false for letter in middle")
	}
}

func TestValidateIdCard_InvalidLastChar(t *testing.T) {
	if validateIdCard("11010519900101123Y") {
		t.Fatal("expected false for invalid last char Y")
	}
	if validateIdCard("11010519900101123@") {
		t.Fatal("expected false for special char in last")
	}
}

// ======================== UserSearch 测试 ========================

func TestUserSearch_Success(t *testing.T) {
	s := &Service{}
	resp, err := s.UserSearch(context.Background(), &pb.UserSearchReq{})
	if err != nil {
		t.Fatalf("UserSearch failed: %v", err)
	}
	// 只要不报错且返回了列表即可
	if resp.List == nil {
		t.Fatal("expected non-nil list")
	}
}

// ======================== Sms 测试 ========================

func TestSms_Success(t *testing.T) {
	defer cleanSmsCode("13800138001")

	s := &Service{}
	resp, err := s.Sms(context.Background(), &pb.SmsReq{Phone: "13800138001"})
	if err != nil {
		t.Fatalf("Sms failed: %v", err)
	}
	if resp.Code == "" {
		t.Fatal("代码不能为空")
	}

	// 验证验证码已存入 Redis
	key := fmt.Sprintf("sms:%v", "13800138001")
	code, err := config.RDB.Get(config.Ctx, key).Result()
	if err != nil {
		t.Fatalf("failed to get code from redis: %v", err)
	}
	if code != resp.Code {
		t.Fatalf("redis code %s != response code %s", code, resp.Code)
	}
}
