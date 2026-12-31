package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Application struct {
	Name            string
	Address         string
	GRPCServer      *grpc.Server
	ShutdownTimeout time.Duration
}

func NewGRPCServer(opts ...grpc.ServerOption) *grpc.Server {
	baseOpts := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(
			UnaryRecoveryInterceptor,
			UnaryLogInterceptor,
		),
	}
	baseOpts = append(baseOpts, opts...)
	return grpc.NewServer(baseOpts...)
}

func (a *Application) RunGRPC(cleanup func()) error {
	if a.GRPCServer == nil {
		return errors.New("grpc server is nil")
	}

	listener, err := net.Listen("tcp", a.Address)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", a.Address, err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serveErrCh := make(chan error, 1)
	go func() {
		log.Printf("%s server started on %s", a.Name, a.Address)
		if err := a.GRPCServer.Serve(listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			serveErrCh <- fmt.Errorf("serve grpc: %w", err)
		}
		close(serveErrCh)
	}()

	var runErr error
	select {
	case <-ctx.Done():
		log.Printf("Shutdown signal received for %s, stopping gRPC server...", a.Name)
	case err := <-serveErrCh:
		runErr = err
	}

	timeout := a.ShutdownTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	stopped := make(chan struct{})
	go func() {
		a.GRPCServer.GracefulStop()
		close(stopped)
	}()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	select {
	case <-stopped:
	case <-shutdownCtx.Done():
		log.Printf("GracefulStop timed out after %s; forcing Stop()", timeout)
		a.GRPCServer.Stop()
		<-stopped
	}

	if cleanup != nil {
		cleanup()
	}

	log.Printf("%s server stopped.", a.Name)
	return runErr
}

func UnaryRecoveryInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (resp any, err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[gRPC] PANIC recovered in %s: %v\n%s", info.FullMethod, r, debug.Stack())
			err = status.Error(codes.Internal, "internal server error")
		}
	}()
	return handler(ctx, req)
}

func UnaryLogInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	duration := time.Since(start)
	st, _ := status.FromError(err)

	log.Printf("[gRPC] Method: %s | Duration: %v | Status: %v", info.FullMethod, duration, st.Code())
	return resp, err
}
