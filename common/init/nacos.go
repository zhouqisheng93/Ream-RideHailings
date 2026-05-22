package init

import (
	"fmt"
	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"github.com/spf13/viper"
	"taxi25k/common/config"

	"strings"
)

type Nacos struct {
	Addr        string
	Port        int
	NamespaceID string
	Group       string
	DataId      string
	Username    string
	Password    string
}

func NacosInit() {
	viper.SetConfigFile("../../nacos_dev.yaml")
	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}
	var r1 Nacos
	err = viper.UnmarshalKey("nacos", &r1)
	if err != nil {
		panic(err)
	}
	fmt.Println("nacos连接成功")
	serverConfigs := []constant.ServerConfig{
		{
			IpAddr: r1.Addr,
			Port:   uint64(r1.Port),
		},
	}
	// 客户端配置
	clientConfig := constant.ClientConfig{
		NamespaceId:         r1.NamespaceID, // 如果不需要命名空间，可以留空
		TimeoutMs:           5000,
		NotLoadCacheAtStart: true,
		LogDir:              "/tmp/nacos/log",
		CacheDir:            "/tmp/nacos/cache",
		LogLevel:            "debug",
	}

	// 创建配置客户端
	configClient, err := clients.CreateConfigClient(map[string]interface{}{
		"serverConfigs": serverConfigs,
		"clientConfig":  clientConfig,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(configClient)
	config1, err := configClient.GetConfig(vo.ConfigParam{
		DataId: r1.DataId,
		Group:  r1.Group,
	})
	fmt.Println(config1)
	viper.Reset()
	viper.SetConfigType("yaml")
	err = viper.ReadConfig(strings.NewReader(config1))
	if err != nil {
		panic(err)
	}
	err = viper.Unmarshal(&config.ConfigData)
	if err != nil {
		panic(err)
	}
	fmt.Println("数据库配置成功", config.ConfigData)
}
