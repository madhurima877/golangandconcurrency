package events

import (
	"context"
	"encoding/json"
	"time"

	"github.com/segmentio/kafka-go"
)

type ClickEvent struct {
	Code string    `json:"code"`
	IP   string    `json:"ip"`
	Time time.Time `json:"time"`
}
type Producer struct {
	w *kafka.Writer
}

func NewProducer(broker, topic string) *Producer {
	return &Producer{w: &kafka.Writer{
		Addr:         kafka.TCP(broker),
		Topic:        topic,
		BatchTimeout: 10 * time.Millisecond,
	}}
}
func (p *Producer) Publish(ctx context.Context, ev ClickEvent) error {
	data, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	if err := p.w.WriteMessages(ctx, kafka.Message{Key: []byte(ev.Code), Value: data}); err != nil {
		return err
	}
	return nil
}
func (p *Producer) Close() error {
	return p.w.Close()
}
