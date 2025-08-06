package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type ValkeyClient struct {
	Client *redis.Client
}

func NewValkeyClient() (*ValkeyClient, error) {
	addr := getEnvOrDefault("VALKEY_ADDR", "okblog-valkey:6379")
	password := getEnvOrDefault("VALKEY_PASSWORD", "")
	db := 0 // Use default DB

	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	// Test the connection
	ctx := context.Background()
	_, err := client.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Valkey: %w", err)
	}

	log.Printf("Connected to Valkey at %s", addr)

	return &ValkeyClient{Client: client}, nil
}

func (c *ValkeyClient) Close() error {
	return c.Client.Close()
}

func (c *ValkeyClient) Get(ctx context.Context, key string) (string, error) {
	result, err := c.Client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil // Key doesn't exist
	}
	return result, err
}

func (c *ValkeyClient) Set(ctx context.Context, key, value string) error {
	return c.Client.Set(ctx, key, value, 0).Err()
}

func (c *ValkeyClient) SetWithTTL(ctx context.Context, key, value string, ttl time.Duration) error {
	return c.Client.Set(ctx, key, value, ttl).Err()
}

func (c *ValkeyClient) Exists(ctx context.Context, key string) (bool, error) {
	result, err := c.Client.Exists(ctx, key).Result()
	return result > 0, err
}
