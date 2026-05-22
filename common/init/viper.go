package init

import (
	"fmt"
	"github.com/spf13/viper"
	"taxi25k/common/config"
)

func ViperInit() {
	viper.SetConfigFile("../../config.yaml")
	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}
	err = viper.Unmarshal(&config.ConfigData)
	if err != nil {
		panic(err)
	}
	fmt.Println("数据库配置成功", config.ConfigData)
}
