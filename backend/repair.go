package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

func main() {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

	keys, err := rdb.Keys(ctx, "alarm:*").Result()
	if err != nil {
		panic(err)
	}

	for _, k := range keys {
		if k == "alarm" { // skip the zset key itself
			continue
		}
		h, err := rdb.HGetAll(ctx, k).Result()
		if err != nil {
			fmt.Println("error reading", k, err)
			continue
		}
		if len(h) == 0 {
			continue
		}

		id := k[len("alarm:"):]
		timeMs, _ := strconv.ParseInt(h["timeMs"], 10, 64)

		// put into zset
		if err := rdb.ZAdd(ctx, "alarm", redis.Z{
			Score:  float64(timeMs),
			Member: id,
		}).Err(); err != nil {
			fmt.Println("error ZAdd", id, err)
			continue
		}

		fmt.Println("Re-added", id, "with time", timeMs)
	}

	fmt.Println("Repair done!")
}
