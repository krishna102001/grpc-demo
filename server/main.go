package main

import (
	"log"
	"net"

	pb "github.com/krishna102001/grpc-demo/proto"
	"google.golang.org/grpc"
)

// define the port
const (
	port = ":8080"
)

// this is struct where pb(proto buff .pb.go file) is imported
type helloServer struct {
	pb.GreetServiceServer
}

func main() {
	//listen on port
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Failed to start the server %v", err)
	}

	//create a new gRPC server
	grpcServer := grpc.NewServer()

	//register the services with gRPC server
	pb.RegisterGreetServiceServer(grpcServer, &helloServer{})
	log.Printf("server started at %v", lis.Addr())

	// lis is the port and server need to start there only
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to start : %v", err)
	}

}
