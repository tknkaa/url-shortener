package store

import (
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
)

type redisStore struct {
	client *redis.Client
}

func (s *redisStore) Save(ctx context.Context, code, url string) error {
	return s.client.Set(ctx, code, url, 0).Err()
}

func (s *redisStore) Find(ctx context.Context, code string) (string, bool, error) {
	url, err := s.client.Get(ctx, code).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	return url, err == nil, err
}
