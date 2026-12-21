package main

import (
	"context"
	"log"
	"net"
	"os"
	grpcServer "url-shortener/internal/grpcserver"
	"url-shortener/internal/statspb"
	"url-shortener/internal/store"

	"google.golang.org/grpc"
)

func main() {
	ctx := context.Background()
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
	log.Println("grpc stats server on", lis.Addr())
	if err := gs.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
