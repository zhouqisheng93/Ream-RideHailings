package config

import (
	"context"
	"github.com/go-redis/redis/v8"
	"github.com/olivere/elastic/v7"
	"gorm.io/gorm"

	pbd "taxi25k/common/proto/driver"
	pbo "taxi25k/common/proto/order"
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
