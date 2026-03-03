package main

import (
	"context"
	"gin-study/pb"
	"net"

	"google.golang.org/grpc"
)

type SayNameServerImpl struct {
	pb.UnimplementedSayNameServer
}

func (s *SayNameServerImpl) SayHello(ctx context.Context, in *pb.Teacher) (*pb.Teacher, error) {
	return &pb.Teacher{
		Age:  in.Age,
		Name: in.Name,
	}, nil
}

func main() {
	//1. 初始化一个grpc对象
	gServer := grpc.NewServer()

	//2.注册服务
	pb.RegisterSayNameServer(gServer, new(SayNameServerImpl))
	//3.设置监听，指定IP、PORT
	listener, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		panic(err)
	}
	//4.启动服务
	if err := gServer.Serve(listener); err != nil {
		panic(err)
	}
}
