// Package redisx Redis 缓存封装（对应 Java 版 com.ruoyi.common.core.redis.RedisCache）。
package redisx

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"ruoyi/config"
)

var client *redis.Client

// Init 初始化 redis 连接
func Init() {
	c := config.RedisConfig()
	client = redis.NewClient(&redis.Options{
		Addr:         joinHostPort(c.Host, c.Port),
		Password:     c.Password,
		DB:           c.Database,
		DialTimeout:  time.Duration(c.Timeout) * time.Second,
		PoolSize:     c.Pool.MaxActive,
		MinIdleConns: c.Pool.MaxIdle,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		panic("redis 连接失败: " + err.Error())
	}
}

// Client 获取 redis 客户端
func Client() *redis.Client { return client }

// GetCacheObject 获取缓存对象（泛型版 getCacheObject）
func GetCacheObject[T any](key string) (T, bool) {
	var out T
	val, err := client.Get(context.Background(), key).Result()
	if err != nil {
		return out, false
	}
	if err := json.Unmarshal([]byte(val), &out); err != nil {
		return out, false
	}
	return out, true
}

// SetCacheObject 设置缓存对象（无过期时间）
func SetCacheObject(key string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return client.Set(context.Background(), key, data, 0).Err()
}

// SetCacheObjectExpire 设置缓存对象并指定过期时间（分钟）
func SetCacheObjectExpire(key string, value any, minutes int) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return client.Set(context.Background(), key, data, time.Duration(minutes)*time.Minute).Err()
}

// DeleteObject 删除缓存对象
func DeleteObject(keys ...string) {
	client.Del(context.Background(), keys...)
}

// Keys 模糊查询 key 列表
func Keys(pattern string) []string {
	var result []string
	iter := client.Scan(context.Background(), 0, pattern, 100).Iterator()
	for iter.Next(context.Background()) {
		result = append(result, iter.Val())
	}
	return result
}

// HasKey 是否存在 key
func HasKey(key string) bool {
	n, _ := client.Exists(context.Background(), key).Result()
	return n > 0
}

// GetCacheStr 获取字符串缓存（验证码等纯文本）
func GetCacheStr(key string) (string, bool) {
	val, err := client.Get(context.Background(), key).Result()
	if err != nil {
		return "", false
	}
	return val, true
}

// SetCacheStr 设置字符串缓存（分钟过期）
func SetCacheStr(key, value string, minutes int) error {
	return client.Set(context.Background(), key, value, time.Duration(minutes)*time.Minute).Err()
}

// Incr 自增计数（密码错误次数等）
func Incr(key string, minutes int) int64 {
	ctx := context.Background()
	n, _ := client.Incr(ctx, key).Result()
	client.Expire(ctx, key, time.Duration(minutes)*time.Minute)
	return n
}

func joinHostPort(host string, port int) string {
	return host + ":" + strconv.Itoa(port)
}
