package config

import (
	"context"
	"github.com/go-redis/redis/v8"
	"github.com/olivere/elastic/v7"
	"gorm.io/gorm"
	pbl "taxi25k/common/proto/location"

	pbc "taxi25k/common/proto/comment"
	pbd "taxi25k/common/proto/driver"
	pbm "taxi25k/common/proto/msg"
	pbo "taxi25k/common/proto/order"
	pba "taxi25k/common/proto/pay"
	pbp "taxi25k/common/proto/price"
	pbu "taxi25k/common/proto/user"
)

var ConfigData Config
var DB *gorm.DB
var RDB *redis.Client
var Ctx = context.Background()
var EsClient *elastic.Client
var UserClient pbu.UserClient
var DriverClient pbd.DriverClient
var OrderClient pbo.OrderClient
var PriceClient pbp.PriceClient
var LocationClient pbl.LocationClient
var PayClient pba.PayClient
var CommentClient pbc.CommentClient
var MsgClient pbm.MsgClient
