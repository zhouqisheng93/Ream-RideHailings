package init

import (
	"fmt"
	"google.golang.org/grpc"
	"strconv"
	"taxi25k/common/config"
	"taxi25k/common/nacos_utils"
	pb "taxi25k/common/proto/user"
)

func GrpcUserClient() {

	nacos_utils.NacosInit()

	ip, port := nacos_utils.GetServiceNacos(nacos_utils.NACOS_GRPC_SERVCIE_NAME)
	conn, err := grpc.Dial(ip+":"+strconv.Itoa(port), grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	// 2. 实例化gRPC客户端
	config.UserClient = pb.NewUserClient(conn)
}
