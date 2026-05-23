package nacos_utils

import (
	"encoding/json"
	"fmt"

	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/clients/naming_client"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
)

const (
	NACOS_HOST              = "115.190.236.195"
	NACOS_PORT              = 8848
	NACOS_NAMESPACE_ID      = "public"
	NACOS_GROUP             = "DEFAULT_GROUP"
	NACOS_GRPC_SERVCIE_NAME = "grpc_service_nacos_user"
)

var namingClient naming_client.INamingClient

func NacosInit() {
	serverConfigs := []constant.ServerConfig{
		{
			IpAddr: NACOS_HOST,
			Port:   NACOS_PORT,
		},
	}
	// 客户端配置
	clientConfig := constant.ClientConfig{
		NamespaceId:         NACOS_NAMESPACE_ID, // 如果不需要命名空间，可以留空
		TimeoutMs:           5000,
		NotLoadCacheAtStart: true,
		LogDir:              "/tmp/nacos/log",
		CacheDir:            "/tmp/nacos/cache",
		LogLevel:            "debug",
	}

	// 创建配置客户端
	configClient, err := clients.CreateNamingClient(map[string]interface{}{
		"serverConfigs": serverConfigs,
		"clientConfig":  clientConfig,
	})
	if err != nil {
		fmt.Println("nacos 客户端获取失败")
		return
	}

	namingClient = configClient
}

func RegisterServiceNacos(serviceName string, ip string, port int) {
	success, err := namingClient.RegisterInstance(vo.RegisterInstanceParam{
		Ip:          ip,
		Port:        uint64(port),
		ServiceName: serviceName,
		GroupName:   NACOS_GROUP, // 默认值DEFAULT_GROUP
	})
	if err != nil || !success {
		fmt.Printf("nacos 服务注册失败：%v", err)
	}

	fmt.Printf("GRPC 服务【%s】注册成功: %s:%v\n", serviceName, ip, port)
}

func GetServiceNacos(serviceName string) (string, int) {
	services, err := namingClient.GetService(vo.GetServiceParam{
		ServiceName: serviceName,
		GroupName:   NACOS_GROUP, // 默认值DEFAULT_GROUP
	})
	if err != nil {
		fmt.Printf("nacos 服务获取失败:%v", err)
		return "", 0
	}

	jsonDate1, _ := json.Marshal(services)
	fmt.Println("服务信息:", string(jsonDate1))

	jsonDate2, _ := json.Marshal(services.Hosts)
	fmt.Println("服务信息-host:", string(jsonDate2))

	service := services.Hosts[0]
	return service.Ip, int(service.Port)
}
