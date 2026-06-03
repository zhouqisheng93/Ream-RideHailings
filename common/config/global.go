package config

import (
	"context" //Go标准库上下文
<<<<<<< HEAD
	"github.com/go-pay/gopay/alipay/v3"
	"github.com/go-redis/redis/v8"    //Redis客户端库V8版本,用于缓存.分布式锁等操作
	"github.com/olivere/elastic/v7"   //Elastic客户端V7版本,用于日志.数据的全文检索和存储
	"gorm.io/gorm"                    //Gorm ORM库,用于数据库操作
=======
	couponPb "taxi25k/common/proto/coupon"
>>>>>>> master
	pbd "taxi25k/common/proto/driver" //Driver服务的Proto生成代码,提供司机端相关的gRPC接口
	pbs "taxi25k/common/proto/map"
	pbo "taxi25k/common/proto/order"       //提供用户相关的gRPC接口
	pbu "taxi25k/common/proto/user"        //提供用户相关的gRPC接口
	pbt "taxi25k/common/proto/tracking"    //追踪服务Proto

	"github.com/go-redis/redis/v8"  //Redis客户端库V8版本,用于缓存.分布式锁等操作
	"github.com/olivere/elastic/v7" //Elastic客户端V7版本,用于日志.数据的全文检索和存储
	"google.golang.org/grpc"        //gRPC框架
	"gorm.io/gorm"                  //Gorm ORM库,用于数据库操作
)

var (
<<<<<<< HEAD
	ConfigData   Config
	DB           *gorm.DB
	RDB          *redis.Client
	Ctx          = context.Background()
	EsClient     *elastic.Client
	UserClient   pbu.UserClient
	DriverClient pbd.DriverClient
	OrderClient  pbo.OrderClient
	MapClient    pbs.MapClient
	GoPayClient  *alipay.ClientV3
=======
	ConfigData     Config
	DB             *gorm.DB
	RDB            *redis.Client
	Ctx            = context.Background()
	EsClient       *elastic.Client
	UserClient     pbu.UserClient
	DriverClient   pbd.DriverClient
	OrderClient    pbo.OrderClient
	MapClient      pbs.MapClient
	CouponClient   couponPb.CouponServiceClient
	TrackingClient pbt.TrackingClient       // 位置追踪服务客户端
	DriverConn     *grpc.ClientConn         // driver-srv的gRPC连接，供文档等服务复用
>>>>>>> master
)
