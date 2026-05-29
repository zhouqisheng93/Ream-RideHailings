package init

import (
	"fmt"
<<<<<<< HEAD
=======
	"strconv"
	"taxi25k/common/bao"
>>>>>>> master
	"taxi25k/common/config"
	"taxi25k/common/nacos_utils"
	pb "taxi25k/common/proto/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func GrpcInit() {
	userClient()
}

func userClient() {

	nacos_utils.NacosInit()

<<<<<<< HEAD
	ip, port := nacos_utils.GetServiceNacos(nacos_utils.NACOS_GRPC_SERVCIE_NAME)

	conn, err := grpc.NewClient(fmt.Sprintf("%s:%d", ip, port), grpc.WithTransportCredentials(insecure.NewCredentials()))
=======
	ip, port := nacos_utils.GetServiceNacos(bao.NACOS_GRPC_SERVCIE_NAME)
	conn, err := grpc.Dial(ip+":"+strconv.Itoa(port), grpc.WithInsecure())
>>>>>>> master
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	// 2. 实例化gRPC客户端
	config.UserClient = pb.NewUserClient(conn)
}
