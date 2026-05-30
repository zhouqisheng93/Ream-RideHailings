package srv_client

import (
	"fmt"
	"google.golang.org/grpc"
	"taxi25k/common/config"
	pbs "taxi25k/common/proto/map"

	pbd "taxi25k/common/proto/driver"

	pbo "taxi25k/common/proto/order"

	pb "taxi25k/common/proto/user"
)

func GrpcInit() {
	userGrpcInit()   //用户服务端
	driverGrpcInit() //司机服务端
	orderGrpcInit()  //订单服务端
	mapGrpcInit()

}

// 用户微服务
func userGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50051", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	config.UserClient = pb.NewUserClient(conn)

}

// 司机服务端
func driverGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50052", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}

	// 2. 实例化gRPC客户端
	config.DriverClient = pbd.NewDriverClient(conn)
	// 3. 保存连接供文档等服务复用
	config.DriverConn = conn

}

// 订单服务端
func orderGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50053", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}

	// 2. 实例化gRPC客户端
	config.OrderClient = pbo.NewOrderClient(conn)

} // 订单服务端
func mapGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50059", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}

	// 2. 实例化gRPC客户端
	config.MapClient = pbs.NewMapClient(conn)

}
