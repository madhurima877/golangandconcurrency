package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"url-shortener/internal/events"
	"url-shortener/internal/handler"
	"url-shortener/internal/store"

	"github.com/gin-gonic/gin"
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
	p := events.NewProducer(getEnv("KAFKA_BROKER", "localhost:9092"), "clicks")
	h := handler.New(s, p)
	r := gin.Default()
	h.Register(r)
	srv := &http.Server{
		Addr:    ":" + getEnv("PORT", "8080"),
		Handler: r,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}

	}()
	log.Println("api listening on", srv.Addr)
	<-ctx.Done()
	log.Println("shutting down...")
	shutdownCTx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCTx); err != nil {
		log.Println("http shutdown:", err)
	}
	if err := p.Close(); err != nil {
		log.Println("kafka close:", err)
	}
	log.Println("bye")

}
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
