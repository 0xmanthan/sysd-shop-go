// Redis, ready to use (incident 03 onwards). It connects the first time you use it.
//
//	v, err := rdb.Get(ctx, "key").Result()        -> the value; err == redis.Nil when missing
//	err := rdb.Set(ctx, "key", "value", 30*time.Second).Err()  -> store for 30 seconds
//	err := rdb.Del(ctx, "key").Err()               -> remove
package main

import (
	"log"
	"os"

	"github.com/redis/go-redis/v9"
)

var rdb = newRedis()

func newRedis() *redis.Client {
	url := os.Getenv("REDIS_URL")
	if url == "" {
		url = "redis://redis:6379"
	}
	opt, err := redis.ParseURL(url)
	if err != nil {
		log.Fatal(err)
	}
	return redis.NewClient(opt)
}
