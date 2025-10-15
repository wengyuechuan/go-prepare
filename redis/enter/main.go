package enter

import "github.com/go-redis/redis/v8"

var RDB *redis.Client

func Init() {
	RDB = redis.NewClient(&redis.Options{
		Addr:     "43.138.43.19:6379",
		Password: "36578971wyc-",
		DB:       0,
	})
}
