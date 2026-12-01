package main

import (
	"context"
	"fmt"
	"log"
	"net"
	pb "service/proto"

	"flag"

	auth "service/auth"
	sim "service/sim"

	"google.golang.org/grpc"
)

var (
// port = flag.Int("port", 50051, "The server port")
)

type server struct {
	pb.UnimplementedServiceServer
}

func (s *server) ServiceFunction(_ context.Context, in *pb.ServiceRequest) (*pb.ServiceReply, error) {
	reply, err := sim.Run(in.GetMessage())

	if err != nil {
		return &pb.ServiceReply{Reply: "err"}, nil
	} else {
		return &pb.ServiceReply{Reply: reply}, nil
	}

}

func main() {
	var user_port int
	fmt.Print("Port number: ")
	fmt.Scan(&user_port)

	var secret_key string
	fmt.Print("Secret key: ")
	fmt.Scan(&secret_key)

	var port2 = flag.Int("port", user_port, "The server port")
	flag.Parse()

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port2))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer(grpc.UnaryInterceptor(auth.AuthInterceptor(secret_key)))
	pb.RegisterServiceServer(s, &server{})
	log.Printf("server listening at %v", lis.Addr())

	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
