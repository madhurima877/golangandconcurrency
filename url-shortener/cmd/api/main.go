package main

import (
	"context"
	"log"
	"os"
	"url-shortener/internal/handler"
	"url-shortener/internal/store"

	"github.com/gin-gonic/gin"
)

func main() {
	ctx := context.Background()
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	port := getEnv("PORT", "8080")
	s, err := store.New(ctx, redisAddr)
	if err != nil {
		log.Fatal(err)
	}
	if err := s.Ping(ctx); err != nil {
		log.Fatal(err)
	}
	h := handler.New(s)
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
