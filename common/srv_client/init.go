package srv_client

import (
	"fmt"
	"google.golang.org/grpc"
	"taxi25k/common/config"
	pbc "taxi25k/common/proto/comment"
	pbd "taxi25k/common/proto/driver"
	pbl "taxi25k/common/proto/location"
	pbm "taxi25k/common/proto/msg"
	pbo "taxi25k/common/proto/order"
	pba "taxi25k/common/proto/pay"
	pbp "taxi25k/common/proto/price"
	pbu "taxi25k/common/proto/user"
)

func GrpcInit() {
	userGrpcInit()     //用户服务端
	driverGrpcInit()   //司机服务端
	orderGrpcInit()    //订单服务端
	priceGrpcInit()    //计价服务端
	locationGrpcInit() //位置服务端
	payGrpcInit()      // 支付服务端
	commentGrpcInit()  //评价服务端
	msgGrpcInit()      //消息服务端
}

// 用户微服务
func userGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50051", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	defer conn.Close()
	// 2. 实例化gRPC客户端
	config.UserClient = pbu.NewUserClient(conn)

}

// 司机服务端
func driverGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50052", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	defer conn.Close()
	// 2. 实例化gRPC客户端
	config.DriverClient = pbd.NewDriverClient(conn)

}

// 订单服务端
func orderGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50053", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	defer conn.Close()
	// 2. 实例化gRPC客户端
	config.OrderClient = pbo.NewOrderClient(conn)

}

// 计价服务端
func priceGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50054", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	defer conn.Close()
	// 2. 实例化gRPC客户端
	config.PriceClient = pbp.NewPriceClient(conn)

}

// 位置服务端
func locationGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50055", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	defer conn.Close()
	// 2. 实例化gRPC客户端
	config.LocationClient = pbl.NewLocationClient(conn)

}

// 支付服务端
func payGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50056", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	defer conn.Close()
	// 2. 实例化gRPC客户端
	config.PayClient = pba.NewPayClient(conn)
}

// 评价服务端
func commentGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50057", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	defer conn.Close()
	// 2. 实例化gRPC客户端
	config.CommentClient = pbc.NewCommentClient(conn)
}

// 消息通知服务端
func msgGrpcInit() {

	conn, err := grpc.Dial("127.0.0.1:50058", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("连接异常： %s\n", err)
	}
	defer conn.Close()
	// 2. 实例化gRPC客户端
	config.MsgClient = pbm.NewMsgClient(conn)
}
