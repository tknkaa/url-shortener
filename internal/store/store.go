package store

import (
	"context"
	"os"

	"github.com/redis/go-redis/v9"
)

type Store interface {
	Save(ctx context.Context, code, url string) error
	Find(ctx context.Context, code string) (string, bool, error)
}

func New() (Store, string) {
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		return &redisStore{client: redis.NewClient(&redis.Options{Addr: addr, Password: os.Getenv("REDIS_PASSWORD")})}, "redis " + addr
	}
	return &memoryStore{links: map[string]string{}}, "memory"
}
