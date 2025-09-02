package main

import (
	"io"
	"log"

	pb "github.com/krishna102001/grpc-demo/proto"
)

func (s *helloServer) SayHelloClientStreaming(stream pb.GreetService_SayHelloClientStreamingServer) error {
	var message []string
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(&pb.MessagesList{Messages: message})
		}
		if err != nil {
			return err
		}
		log.Printf("got the req of %v", req.Name)
		message = append(message, "Hello "+req.Name)
	}

}
