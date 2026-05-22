package init

import (
	"fmt"
	"github.com/go-redis/redis/v8"
	"taxi25k/common/config"
)

func RedisInt() {
	r1 := config.ConfigData.Redis
	Addr := fmt.Sprintf("%s:%d", r1.Host, r1.Port)
	config.RDB = redis.NewClient(&redis.Options{
		Addr:     Addr,
		Password: r1.Password, // no password set
		DB:       r1.Database, // use default DB
	})

	err := config.RDB.Ping(config.Ctx).Err()
	if err != nil {
		panic(err)
	}
	fmt.Println("redis连接成功")
}
