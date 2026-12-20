package main

import (
	"context"
	"log"
	"os"
	"url-shortener/internal/events"
	"url-shortener/internal/handler"
	"url-shortener/internal/store"

	"github.com/gin-gonic/gin"
)

func main() {
	ctx := context.Background()
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	port := getEnv("PORT", "8080")
	broker := getEnv("KAFKA_BROKER", "localhost:9092")
	p := events.NewProducer(broker, "clicks")
	defer p.Close()
	s, err := store.New(ctx, redisAddr)
	if err != nil {
		log.Fatal(err)
	}
	if err := s.Ping(ctx); err != nil {
		log.Fatal(err)
	}
	h := handler.New(s, p)
	r := gin.Default()
	h.Register(r)

	r.Run(":" + port)
}
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
