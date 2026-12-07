// Contains gRPC server shared across every validation service.
// Handles configuration, auth and server lifecycle.

// Validators provide RunFunc.

package validator

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	pb "github.com/devolaie/lms-validators/proto"

	"google.golang.org/grpc"
)

// Validates a submission.
// Input format is defined by each validator.
// Returned string is stored by the server and returned to students as feedback.
type RunFunc func(input string) (string, error)

// Starts gRPC server
// Requires config:: flags(port, token) or env(PORT, VALIDATOR_TOKEN)
func Serve(run RunFunc) {
	port := flag.Int("port", envInt("PORT", 50051), "port to listen on (env PORT)")
	token := flag.String("token", os.Getenv("VALIDATOR_TOKEN"), "token the server must send (env VALIDATOR_TOKEN)")
	flag.Parse()

	if *token == "" {
		log.Fatal("no auth token: set arg -token or env VALIDATOR_TOKEN")
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer(grpc.UnaryInterceptor(authInterceptor(*token)))
	pb.RegisterServiceServer(s, &server{run: run})

	// separate goroutine for shutdown due to s.Serve blocking
	// lets in-flight validations finish
	go func() {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
		<-stop
		log.Println("shutting down")
		s.GracefulStop()
	}()

	log.Printf("listening on %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

// server adapts RunFunc to generated gRPC service interface
type server struct {
	pb.UnimplementedServiceServer
	run RunFunc
}

func (s *server) ServiceFunction(_ context.Context, in *pb.ServiceRequest) (*pb.ServiceReply, error) {
	reply, err := s.run(in.GetMessage())
	if err != nil {
		log.Printf("validation failed: %v", err)
		return &pb.ServiceReply{Reply: "err"}, nil
	}
	return &pb.ServiceReply{Reply: reply}, nil
}

func envInt(key string, fallback int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return v
	}
	return fallback
}
