package cache

import (
	"context"
	"fmt"
	"log"
	"time"

	"goblog/internal/config"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	client     *redis.Client
	defaultTTL time.Duration
}

func New(cfg *config.Config) (*Cache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("unable to connect to Redis: %w", err)
	}

	log.Printf("Redis connection established at %s", cfg.Redis.Addr)

	return &Cache{
		client:     client,
		defaultTTL: cfg.Performance.CacheDuration,
	}, nil
}

func (c *Cache) Close() error {
	return c.client.Close()
}

func (c *Cache) Get(ctx context.Context, key string) (string, error) {
	val, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil // Key doesn't exist
	}
	return val, err
}

func (c *Cache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if ttl == 0 {
		ttl = c.defaultTTL
	}
	return c.client.Set(ctx, key, value, ttl).Err()
}

func (c *Cache) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return c.client.Del(ctx, keys...).Err()
}

func (c *Cache) DeletePattern(ctx context.Context, pattern string) error {
	iter := c.client.Scan(ctx, 0, pattern, 0).Iterator()
	keys := []string{}

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		return err
	}

	if len(keys) > 0 {
		return c.client.Del(ctx, keys...).Err()
	}

	return nil
}

func (c *Cache) Exists(ctx context.Context, key string) (bool, error) {
	val, err := c.client.Exists(ctx, key).Result()
	return val > 0, err
}

// Cache key helpers
func PostKey(slug string) string {
	return fmt.Sprintf("post:%s", slug)
}

func PostsPageKey(page int) string {
	return fmt.Sprintf("posts:page:%d", page)
}

func CategoryKey(slug string) string {
	return fmt.Sprintf("category:%s", slug)
}

func CategoryPostsKey(slug string, page int) string {
	return fmt.Sprintf("category:%s:posts:page:%d", slug, page)
}

func TagKey(slug string) string {
	return fmt.Sprintf("tag:%s", slug)
}

func TagPostsKey(slug string, page int) string {
	return fmt.Sprintf("tag:%s:posts:page:%d", slug, page)
}

func CategoriesKey() string {
	return "categories:all"
}

func TagsKey() string {
	return "tags:all"
}
