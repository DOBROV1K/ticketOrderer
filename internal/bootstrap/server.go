package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"ticketOrderer/internal/api/httpapi"
)

func runTogether(ctx context.Context, workers ...func(context.Context) error) error {
	group, ctx := errgroup.WithContext(ctx)
	for _, worker := range workers {
		group.Go(func() error { return worker(ctx) })
	}
	return group.Wait()
}

func runHTTP(ctx context.Context, addr string, handler http.Handler) error {
	server := http.Server{
		Addr: addr, Handler: handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	stopped := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		select {
		case <-ctx.Done():
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := server.Shutdown(shutdownCtx); err != nil {
				server.Close()
			}
		case <-stopped:
		}
	}()
	slog.Info("HTTP server starting", "addr", addr)
	err := server.ListenAndServe()
	close(stopped)
	<-done
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func runGRPC(ctx context.Context, listener net.Listener, server *grpc.Server) error {
	stopped := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		select {
		case <-ctx.Done():
			server.Stop()
		case <-stopped:
		}
	}()
	slog.Info("gRPC server starting", "addr", listener.Addr())
	err := server.Serve(listener)
	close(stopped)
	<-done
	if errors.Is(err, grpc.ErrServerStopped) {
		return nil
	}
	return err
}

func runGateway(ctx context.Context, httpAddr, grpcAddr string, server *grpc.Server,
	register func(context.Context, *runtime.ServeMux, *grpc.ClientConn) error,
	bodyLimit int64, workers ...func(context.Context) error) error {
	listener, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return err
	}
	defer listener.Close()

	address := listener.Addr().(*net.TCPAddr)
	ip := address.IP
	if ip.IsUnspecified() {
		ip = net.IPv4(127, 0, 0, 1)
	}
	endpoint := net.JoinHostPort(ip.String(), strconv.Itoa(address.Port))
	conn, err := grpc.NewClient(endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()

	gateway := httpapi.NewGateway()
	if err := register(ctx, gateway, conn); err != nil {
		return err
	}
	workers = append(workers,
		func(ctx context.Context) error { return runHTTP(ctx, httpAddr, httpapi.BodyLimit(gateway, bodyLimit)) },
		func(ctx context.Context) error { return runGRPC(ctx, listener, server) },
	)
	return runTogether(ctx, workers...)
}
