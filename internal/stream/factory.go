package stream

import (
	"os"
	"strconv"
	"time"

	"github.com/Tencent/OLD-MONKEY/internal/types/interfaces"
)

// 
const (
	TypeMemory = "memory"
	TypeRedis  = "redis"
)

// NewStreamManager 
func NewStreamManager() (interfaces.StreamManager, error) {
	switch os.Getenv("STREAM_MANAGER_TYPE") {
	case TypeRedis:
		db, err := strconv.Atoi(os.Getenv("REDIS_DB"))
		if err != nil {
			db = 0
		}
		ttl := time.Hour // 1
		return NewRedisStreamManager(
			os.Getenv("REDIS_ADDR"),
			os.Getenv("REDIS_PASSWORD"),
			db,
			os.Getenv("REDIS_PREFIX"),
			ttl,
		)
	default:
		return NewMemoryStreamManager(), nil
	}
}
