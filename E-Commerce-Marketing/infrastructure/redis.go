package infrastructure

import (
	"context"
	"fmt"

	"github.com/yangnp/E-Commerce-Marketing/utils/load_config"

	"github.com/redis/go-redis/v9"
)

// RDBs 所有 Redis 客户端，按 yaml 中的逻辑名索引
var RDBs map[string]*redis.Client

// InitRedis 按配置名初始化多个 Redis 客户端，连接池参数和超时由库内部管理
func InitRedis(cfgs map[string]load_config.CacheConfig) error {
	RDBs = make(map[string]*redis.Client, len(cfgs))
	for name, cfg := range cfgs {
		client := redis.NewClient(&redis.Options{
			Username:     cfg.Username,
			Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
			Password:     cfg.Password,
			DB:           cfg.DB,
			PoolSize:     cfg.PoolSize,
			DialTimeout:  cfg.DialTimeout.Duration,
			ReadTimeout:  cfg.ReadTimeout.Duration,
			WriteTimeout: cfg.WriteTimeout.Duration,
		})

		if err := client.Ping(context.Background()).Err(); err != nil {
			return fmt.Errorf("connect redis [%s]: %w", name, err)
		}

		RDBs[name] = client
	}
	return nil
}

// RDB 返回默认客户端（逻辑名 default）
func RDB() *redis.Client {
	return RDBs["default"]
}

// GetRDB 按逻辑名返回指定客户端，名字不存在返回 nil
func GetRDB(name string) *redis.Client {
	return RDBs[name]
}
