package api

import (
	"encoding/base64"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/goccy/go-json"
	"io"
	"net/http"
	"strconv"
	"taxi25k/RabbitMQ"
	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/models"
	"taxi25k/common/pkg"
	"taxi25k/common/pkg/consts"
	pbu "taxi25k/common/proto/user"
	"time"
)

func Sms(c *gin.Context) {
	var form request.SmsRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.UserClient.Sms(c, &pbu.SmsReq{Phone: form.Phone})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

func Register(c *gin.Context) {
	var form request.RegisterRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.UserClient.Register(c, &pbu.RegisterReq{
		Phone:    form.Phone,
		Password: form.Phone,
		Code:     form.Phone,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}
func Login(c *gin.Context) {
	var form request.LoginRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.UserClient.Login(c, &pbu.LoginReq{
		Phone:    form.Phone,
		Password: form.Password,
		Code:     form.Code,
		Type:     int64(form.Type),
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}

	// 查询用户角色，注入 JWT
	role := consts.RolePassenger
	var user models.User
	if err := config.DB.First(&user, r.Id).Error; err == nil {
		role = user.Role
	}

	token, _ := pkg.TokenHandler(strconv.FormatInt(r.Id, 10), role)
	pkg.SuccessResponse(c, gin.H{
		"token": token,
		"user": gin.H{
			"id":       r.Id,
			"role":     role,
			"roleName": consts.RoleName[role],
		},
	})
}

func UserUp(c *gin.Context) {
	var form request.UpUserRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.UserClient.UserUp(c, &pbu.UserUpReq{
		Id:       int64(form.Id),
		NickName: form.NickName,
		Avatar:   form.Avatar,
		IdCard:   form.IdCard,
		IsName:   form.IsName,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

func UserSearch(c *gin.Context) {
	r, err := config.UserClient.UserSearch(c, &pbu.UserSearchReq{})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	} else {
		pkg.SuccessResponse(c, r)
		return
	}
}

func RealNameRegister(c *gin.Context) {
	var form request.RealNameRegisterRequest
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(200, gin.H{
			"code": 500,
			"msg":  "请求参数缺失",
			"data": nil,
		})
		return
	}
	r, err := config.UserClient.RealNameRegister(c, &pbu.RealNameRegisterReq{
		UserId: int64(form.UserId),
		IsName: form.IsName,
		IdCard: form.IdCard,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	if r.Success {
		pkg.SuccessResponse(c, r)
	} else {
		pkg.FailResponse(c, r.Message)
	}
}

func Weather(c *gin.Context) {
	var form request.WeatherRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数缺失"})
		return
	}
	str1 := pkg.GetSetTianqi(form.City)
	list := pkg.Tianqi(str1)
	pkg.SuccessResponse(c, list)
}

func Seckill(c *gin.Context) {
	key := "yanjin"
	var form request.SeckillRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数缺失"})
		return
	}
	num, err := config.RDB.LPop(config.Ctx, key).Result()
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	nums := pkg.Snow()
	RShop := pkg.RabbitMqShop{
		OrderNum: strconv.FormatInt(nums, 10),
		ShopId:   strconv.Itoa(form.Gid),
		Uid:      form.Uid,
		Times:    int(time.Now().Add(time.Minute * 1).Unix()),
		Status:   "未支付",
	}
	jsonData, _ := json.Marshal(RShop)
	rabbitmq := RabbitMQ.NewRabbitMQSimple(RabbitMQ.ADDORDER)
	rabbitmq.PublishSimple(string(jsonData))
	fmt.Println("发送成功！")
	pkg.SuccessResponse(c, num)
}

func BaiDuFace(c *gin.Context) {
	// 1. 读取配置（和原来保持一致）
	data := config.ConfigData.BaiDuFace
	configDate := pkg.Config{
		ApiKey:    data.ApiKey,
		SecretKey: data.SecretKey,
		GroupID:   data.GroupId,
		AppId:     data.AppId,
		BaseURL:   data.BaseUrl, // 确保你配置里有 BaseURL
	}
	client := pkg.NewBaiduFaceClient(configDate)

	// 2. 从 HTTP 请求中读取上传的文件（关键改动）
	file, err := c.FormFile("image") // 前端上传的字段名是 "image"
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "msg": "获取上传文件失败: " + err.Error()})
		return
	}

	// 3. 基础校验：文件大小（和你 pkg 里的 2MB 限制保持一致）
	if file.Size > 2*1024*1024 {
		c.JSON(400, gin.H{"code": 400, "msg": "图片大小不能超过2MB"})
		return
	}

	// 4. 打开文件并读取内容
	src, err := file.Open()
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": "打开上传文件失败: " + err.Error()})
		return
	}
	defer src.Close()

	// 5. 读取文件内容并转 Base64（兼容你现有的 pkg 逻辑）
	fileBytes, err := io.ReadAll(src)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": "读取文件内容失败: " + err.Error()})
		return
	}
	imgBase64 := base64.StdEncoding.EncodeToString(fileBytes)

	// 6. 调用百度人脸添加接口（和原来保持一致）
	if err := client.BaiDuFaceAdd(imgBase64); err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": "人脸添加失败: " + err.Error()})
		return
	}

	// 7. 成功响应（可以把 face_token 返回给前端）
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "人脸添加成功",
	})
}

// EmergencyContact 紧急救援
func EmergencyContact(c *gin.Context) {
	var form request.EmergencyContactRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.UserClient.EmergencyContact(c, &pbu.EmergencyContactReq{
		UserId:        int64(form.UserId),
		OrderNo:       form.OrderNo,
		EmergencyType: int32(form.EmergencyType),
		Latitude:      form.Latitude,
		Longitude:     form.Longitude,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	if r.Success {
		pkg.SuccessResponse(c, r)
	} else {
		pkg.FailResponse(c, r.Message)
	}
}

// TripShare 行程分享
func TripShare(c *gin.Context) {
	var form request.TripShareRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数错误: "+err.Error())
		return
	}

	r, err := config.UserClient.TripShare(c, &pbu.TripShareReq{
		UserId:  int64(form.UserId),
		OrderNo: form.OrderNo,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	if r.Success {
		pkg.SuccessResponse(c, r)
	} else {
		pkg.FailResponse(c, r.Message)
	}
}
