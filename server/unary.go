package main

import (
	"context"

	pb "github.com/krishna102001/grpc-demo/proto"
)

func (s *helloServer) SayHello(ctx context.Context, req *pb.NoParam) (*pb.HelloResponse, error) {

}
