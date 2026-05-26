package api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/goccy/go-json"
	"net/http"
	"strconv"
	"taxi25k/RabbitMQ"
	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/pkg"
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
	} else {
		token, _ := pkg.TokenHandler(strconv.FormatInt(r.Id, 10))
		pkg.SuccessResponse(c, token)
		return
	}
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
