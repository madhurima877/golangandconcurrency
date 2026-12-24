package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"url-shortener/internal/events"
	"url-shortener/internal/store"

	"github.com/segmentio/kafka-go"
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
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{getEnv("KAFKA_BROKER", "localhost:9092")},
		Topic:   "clicks",
		GroupID: "click-counter",
	})
	defer r.Close()
	log.Println("consumer started")
	for {
		m, err := r.ReadMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				break
			}
			log.Println("read:", err)
			break
		}
		var ev events.ClickEvent
		if err := json.Unmarshal(m.Value, &ev); err != nil {
			log.Println("bad message:", err)
			continue
		}
		if err := s.IncrClicks(ctx, ev.Code); err != nil {
			log.Println("count:", err)
			continue
		}
		log.Println("counted click for", ev.Code)
	}
	log.Println("consumer stopped")

}
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
