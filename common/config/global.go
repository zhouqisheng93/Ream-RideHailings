package config

import (
	"context"
	"github.com/go-redis/redis/v8"
	"github.com/olivere/elastic/v7"
	"gorm.io/gorm"
	pb "taxi25k/common/proto/user"
)

var ConfigData Config
var DB *gorm.DB
var RDB *redis.Client
var Ctx = context.Background()
var EsClient *elastic.Client
var UserClient pb.UserClient
