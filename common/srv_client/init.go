package srv_client

import (
	"fmt"
	"google.golang.org/grpc"
	pbd "taxi25k/common/proto/driver"
	pbo "taxi25k/common/proto/order"
	pbp "taxi25k/common/proto/price"

	"taxi25k/common/config"
	pbu "taxi25k/common/proto/user"
)

func GrpcInit() {
	userGrpcInit()
	driverGrpcInit()
	orderGrpcInit()
	priceGrpcInit()
}
func userGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50051", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	defer conn.Close()
	// 2. 实例化gRPC客户端
	config.UserClient = pbu.NewUserClient(conn)

}
func driverGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50052", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	defer conn.Close()
	// 2. 实例化gRPC客户端
	config.DriverClient = pbd.NewDriverClient(conn)

}
func orderGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50053", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	defer conn.Close()
	// 2. 实例化gRPC客户端
	config.OrderClient = pbo.NewOrderClient(conn)

}
func priceGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50054", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	defer conn.Close()
	// 2. 实例化gRPC客户端
	config.PriceClient = pbp.NewPriceClient(conn)

}
