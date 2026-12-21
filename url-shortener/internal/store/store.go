package store

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type Store struct {
	rbd *redis.Client
}

var ErrNotFound = errors.New("not found")

func New(ctx context.Context, addr string) (*Store, error) {
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	return &Store{rbd: rdb}, nil

}
func (s *Store) Ping(ctx context.Context) error {
	return s.rbd.Ping(ctx).Err()
}
func (s *Store) Save(ctx context.Context, url string, ttl time.Duration) (string, error) {
	id, err := s.rbd.Incr(ctx, "next_id").Result()
	if err != nil {

		return "", err
	}
	code := strconv.FormatInt(id, 36)
	if err := s.rbd.Set(ctx, "url:"+code, url, ttl).Err(); err != nil {
		return "", err
	}
	return code, nil
}
func (s *Store) Get(ctx context.Context, code string) (string, error) {
	url, err := s.rbd.Get(ctx, "url:"+code).Result()
	if err == redis.Nil {
		return "", ErrNotFound
	}
	return url, err
}
func (s *Store) IncrClicks(ctx context.Context, code string) error {
	return s.rbd.Incr(ctx, "clicks:"+code).Err()
}
func (s *Store) Clicks(ctx context.Context, code string) (int64, error) {
	n, err := s.rbd.Get(ctx, "clicks:"+code).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	return n, err
}

func (s *Store) Allow(ctx context.Context, key string, limit int64, window time.Duration) (bool, error) {
	n, err := s.rbd.Incr(ctx, "rate:"+key).Result()
	if err != nil {
		return false, err
	}
	if n == 1 {
		s.rbd.Expire(ctx, "rate:"+key, window)
	}
	return n <= limit, nil
}
