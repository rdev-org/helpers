package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

type Application struct {
	Name       string
	Address    string
	GRPCServer *grpc.Server
}

func NewGRPCServer() *grpc.Server {
	return grpc.NewServer(
		grpc.UnaryInterceptor(UnaryLogInterceptor),
	)
}

func (a *Application) RunGRPC(cleanup func()) {
	listener, err := net.Listen("tcp", a.Address)
	if err != nil {
		log.Fatal("cannot start gRPC server: ", err)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func(name, addr string, server *grpc.Server, lis net.Listener) {
		fmt.Printf("%s server started on %s\n", name, addr)
		if err := server.Serve(lis); err != nil {
			if !errors.Is(err, grpc.ErrServerStopped) {
				log.Fatalf("gRPC server error: %v", err)
			}
		}
	}(a.Name, a.Address, a.GRPCServer, listener)

	sig := <-sigChan
	log.Printf("Received signal %v, shutting down...", sig)

	a.GRPCServer.GracefulStop()
	if cleanup != nil {
		cleanup()
	}
	log.Println("Server stopped gracefully.")
}

func UnaryLogInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	start := time.Now()

	resp, err := handler(ctx, req)

	duration := time.Since(start)
	st, _ := status.FromError(err)

	log.Printf("[gRPC] Method: %s | Duration: %v | Status: %v", info.FullMethod, duration, st.Code())

	return resp, err
}
