package srv_client

import (
	"fmt"
	"log"
	"taxi25k/common/config"
	pbs "taxi25k/common/proto/map"

	couponPb "taxi25k/common/proto/coupon"
	pbd "taxi25k/common/proto/driver"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pbo "taxi25k/common/proto/order"
	pbp "taxi25k/common/proto/personnel"
	pbt "taxi25k/common/proto/tracking"

	pb "taxi25k/common/proto/user"
)

func GrpcInit() {
	userGrpcInit()      //用户服务端
	driverGrpcInit()    //司机服务端
	orderGrpcInit()     //订单服务端
	mapGrpcInit()
	couponGrpcInit()
<<<<<<< HEAD
	trackingGrpcInit()    //追踪服务端
	floodGrpcInit()       //积水上报服务端
	trafficGrpcInit()     //交通提醒服务端
	rainShelterGrpcInit() //避雨上车点服务端
=======
	trackingGrpcInit()  //追踪服务端
	personnelGrpcInit() //人员管理服务端
>>>>>>> dev_yao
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

}

// 优惠卷服务
func couponGrpcInit() {
	conn, err := grpc.NewClient(":50058", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	config.CouponClient = couponPb.NewCouponServiceClient(conn)
}

// 地图服务端
func mapGrpcInit() {
	conn, err := grpc.Dial("127.0.0.1:50059", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	// 2. 实例化gRPC客户端
	config.MapClient = pbs.NewMapClient(conn)

}

// 追踪服务端（司机位置上报）
func trackingGrpcInit() {
	conn, err := grpc.Dial("127.0.0.1:50056", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("追踪服务连接异常： %s\n", err)
	}

	config.TrackingClient = pbt.NewTrackingClient(conn)
}

<<<<<<< HEAD
// 积水上报服务端（道路积水风险评估）
func floodGrpcInit() {
	conn, err := grpc.Dial("127.0.0.1:50057", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("积水服务连接异常： %s\n", err)
	}

	config.FloodConn = conn
}

// 交通提醒服务端（动态路线/事故变道预警）
func trafficGrpcInit() {
	conn, err := grpc.Dial("127.0.0.1:50060", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("交通提醒服务连接异常： %s\n", err)
	}

	config.TrafficConn = conn
}

// 避雨上车点导航服务端（推荐带雨棚的上车点）
func rainShelterGrpcInit() {
	conn, err := grpc.Dial("127.0.0.1:50061", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("避雨上车点服务连接异常： %s\n", err)
	}

	config.RainShelterConn = conn
=======
// 人员管理服务端
func personnelGrpcInit() {
	conn, err := grpc.Dial("127.0.0.1:50058", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("人员管理服务连接异常： %s\n", err)
	}

	config.PersonnelClient = pbp.NewPersonnelClient(conn)
>>>>>>> dev_yao
}
