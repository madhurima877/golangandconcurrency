package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	grpcServer "url-shortener/internal/grpcserver"
	"url-shortener/internal/statspb"
	"url-shortener/internal/store"

	"google.golang.org/grpc"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	s, err := store.New(ctx, getEnv("REDIS_ADDR", "localhost:6379"))
	if err != nil {
		log.Fatal(err)
	}
	if err := s.Ping(ctx); err != nil {
		log.Fatal(err)
	}
	lis, err := net.Listen("tcp", ":"+getEnv("GRPC_PORT", "50051"))
	if err != nil {
		log.Fatal(err)
	}
	gs := grpc.NewServer()
	statspb.RegisterStatsServer(gs, grpcServer.New(s))
	go func() {
		if err := gs.Serve(lis); err != nil {
			log.Fatal(err)
		}
	}()

	log.Println("grpc stats server on", lis.Addr())

	<-ctx.Done()
	log.Println("shutting down. ..")
	gs.GracefulStop()
	log.Println("bye")
}
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
