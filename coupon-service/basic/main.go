package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	couponPb "taxi25k/common/proto/coupon"
	"taxi25k/coupon-service/service"

	"google.golang.org/grpc"

	_ "taxi25k/common/init"
)

func main() {
	flag.Parse()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", "50058"))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()

	couponPb.RegisterCouponServiceServer(s, &service.Server{})

	log.Printf("server listening at %v", lis.Addr())
	if err = s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
