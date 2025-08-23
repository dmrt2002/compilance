package health

import (
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
)

func RedisCheck(rdb *redis.Client) func() error {
	return func() error {
		ctx := context.Background()
		if _, err := rdb.Ping(ctx).Result(); err != nil {
			return errors.New("redis not reachable: " + err.Error())
		}
		return nil
	}
}
