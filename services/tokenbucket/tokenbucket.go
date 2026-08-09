package tokenbucket

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// Create interface for key, client, ctx?
// Also remove panics

// Initalizes buckets in Redis
func InitalizeBucket(key string, tokens int, client *redis.Client, ctx context.Context) {
	err := client.Set(ctx, key, tokens, 0).Err()
	if err != nil {
		panic(err)
	}
}

func CheckBucket(key string, client *redis.Client, ctx context.Context) {
	val := FetchBucket(key, client, ctx)

	if val >= 1 {
		DecrementBucket(key, client, ctx)
	}
}

func RefillBucket(key string, refillAmount int, maxAmount int, client *redis.Client, ctx context.Context) {
	val := FetchBucket(key, client, ctx)
	if val+refillAmount > maxAmount {
		return
	}

	err := client.IncrBy(ctx, key, int64(refillAmount)).Err()
	if err != nil {
		panic(err)
	}
}

func DecrementBucket(key string, client *redis.Client, ctx context.Context) {
	err := client.Decr(ctx, key).Err()
	if err != nil {
		panic(err)
	}
}

func FetchBucket(key string, client *redis.Client, ctx context.Context) int {
	val, err := client.Get(ctx, key).Int()
	if err != nil {
		panic(err)
	}

	return val
}
