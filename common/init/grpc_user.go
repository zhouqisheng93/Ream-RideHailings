package init

import (
	"fmt"
	"strconv"
	"taxi25k/common/bao"
	"taxi25k/common/config"
	"taxi25k/common/nacos_utils"
	pb "taxi25k/common/proto/user"

	"google.golang.org/grpc"
)

func GrpcInit() {
	userClient()
}

func userClient() {

	nacos_utils.NacosInit()

	ip, port := nacos_utils.GetServiceNacos(bao.NACOS_GRPC_SERVCIE_NAME)
	conn, err := grpc.Dial(ip+":"+strconv.Itoa(port), grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	// 2. 实例化gRPC客户端
	config.UserClient = pb.NewUserClient(conn)
}
