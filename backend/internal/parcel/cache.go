package parcel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCache เก็บพัสดุเป็น JSON ใน Redis มี method ครบตาม interface Cache
type RedisCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisCache(client *redis.Client, ttl time.Duration) *RedisCache {
	return &RedisCache{client: client, ttl: ttl}
}

func cacheKey(id int64) string {
	return fmt.Sprintf("parcel:%d", id)
}

func (c *RedisCache) Get(ctx context.Context, id int64) (Parcel, bool, error) {
	data, err := c.client.Get(ctx, cacheKey(id)).Bytes()
	if errors.Is(err, redis.Nil) { // ไม่มี key นี้ ถือเป็นเรื่องปกติ ไม่ใช่ error
		return Parcel{}, false, nil
	}
	if err != nil {
		return Parcel{}, false, err
	}
	var p Parcel
	if err := json.Unmarshal(data, &p); err != nil {
		return Parcel{}, false, err
	}
	return p, true, nil
}

func (c *RedisCache) Set(ctx context.Context, p Parcel) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, cacheKey(p.ID), data, c.ttl).Err()
}

func (c *RedisCache) Delete(ctx context.Context, id int64) error {
	return c.client.Del(ctx, cacheKey(id)).Err()
}
