package main

import (
	"context"
	"log"
	"os"
	"time"
	"url-shortener/internal/statspb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	code := "1"
	if len(os.Args) > 1 {
		code = os.Args[1]
	}
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	client := statspb.NewStatsClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	resp, err := client.GetStats(ctx, &statspb.GetStatsRequest{Code: code})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("code=%s url=%s clicks=%d", resp.GetCode(), resp.GetUrl(), resp.GetClicks())
}
