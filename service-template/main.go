package main

import (
	"context"
	"fmt"
	"log"
	"net"
	pb "sample/proto"

	"flag"

	"google.golang.org/grpc"
)

var (
// port = flag.Int("port", 50051, "The server port")
)

type server struct {
	pb.UnimplementedSampleServiceServer
}

func (s *server) SampleFunction(_ context.Context, in *pb.SampleRequest) (*pb.SampleReply, error) {
	// n := rand.Intn(10)
	// log.Printf("Received: %v | waiting %d seconds", in.GetPingMessage(), n)
	// // time.Sleep(time.Duration(n) * time.Second)
	// log.Printf("Wait done")
	return &pb.SampleReply{PingReply: "Return: " + in.GetPingMessage()}, nil
}

func main() {
	var user_port int
	fmt.Print("Port number: ")
	fmt.Scan(&user_port)
	var port2 = flag.Int("port", user_port, "The server port")

	flag.Parse()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port2))

	if err != nil {
		log.Fatalf("failed to listed: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterSampleServiceServer(s, &server{})
	log.Printf("server listening at %v", lis.Addr())

	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
