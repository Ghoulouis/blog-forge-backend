package database

import (
	"context"
	"log"

	"blog-forge/internal/config"

	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()

func NewRedis(cfg *config.Config) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})

	_, err := rdb.Ping(Ctx).Result()
	if err != nil {
		log.Fatal("failed to connect redis: ", err)
	}

	log.Println("Redis connected")

	return rdb
}
