package redis

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis/v9"
	"github.com/redis/go-redis/v9"
)

// RedisClient is the interface for interacting with Redis
type RedisClient interface {
	Get(key string) (string, error)
	Set(key string, value string) error
	SetEx(key string, value string, ttl time.Duration) error
	Del(key string) error
	LPush(key string, members ...interface{}) error
	LRange(key string) []string
	LLen(key string) int64
	LPop(key string) string
	RPush(key string, members ...interface{}) error
	RLen(key string) int64
	RPop(key string) string
	Incr(key string) error
	Decr(key string) error
	HIncrBy(key, field string, incr int64) error
	HGetAll(key string) map[string]string
	HDel(key, field string) error
	HGetAndDel(key, field string) (string, error)
	SIsMember(key string, value string) bool
	SAdd(key string, members ...interface{}) error
	Exists(key string) (bool, error)
	Rename(oldKey, newKey string) error
	GetLock(key string) (*redsync.Mutex, error)
	ReleaseLock(key string) error
	Expire(key string, ttl time.Duration) error
	FlushAll() error
	Pipeline() redis.Pipeliner
}

// redisClient is the concrete implementation of RedisClient
type redisClient struct {
	client *redis.Client
	rs     *redsync.Redsync
	ctx    context.Context
}

// NewRedisClient initializes and returns a new Redis client
func NewRedisClient(redisHost string, redisPort int, redisPassword string) (RedisClient, error) {
	options := &redis.Options{
		Addr:     fmt.Sprintf("%s:%s", redisHost, strconv.Itoa(redisPort)),
		Password: redisPassword,
		DB:       0,
	}

	client := redis.NewClient(options)
	ctx := context.TODO()

	// Test the connection
	_, err := client.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Redis: %s", err.Error())
	}

	pool := goredis.NewPool(client)
	rs := redsync.New(pool)

	return &redisClient{
		client: client,
		rs:     rs,
		ctx:    ctx,
	}, nil
}

// Get retrieves a value by key
func (r *redisClient) Get(key string) (string, error) {
	return r.client.Get(r.ctx, key).Result()
}

// Set sets a key-value pair with no expiration
func (r *redisClient) Set(key string, value string) error {
	return r.client.Set(r.ctx, key, value, 0).Err()
}

// SetEx sets a key-value pair with an expiration time
func (r *redisClient) SetEx(key string, value string, ttl time.Duration) error {
	return r.client.SetEx(r.ctx, key, value, ttl).Err()
}

// Del deletes a key
func (r *redisClient) Del(key string) error {
	return r.client.Del(r.ctx, key).Err()
}

// LPush pushes elements to the beginning of a list
func (r *redisClient) LPush(key string, members ...interface{}) error {
	return r.client.LPush(r.ctx, key, members...).Err()
}

// LRange retrieves all elements of a list
func (r *redisClient) LRange(key string) []string {
	return r.client.LRange(r.ctx, key, 0, -1).Val()
}

// LLen gets the length of a list
func (r *redisClient) LLen(key string) int64 {
	return r.client.LLen(r.ctx, key).Val()
}

// LPop removes and returns the first element of a list
func (r *redisClient) LPop(key string) string {
	val, err := r.client.LPop(r.ctx, key).Result()
	if err != nil {
		return ""
	}
	return val
}

// RPush pushes elements to the end of a list
func (r *redisClient) RPush(key string, members ...interface{}) error {
	return r.client.RPush(r.ctx, key, members...).Err()
}

// RLen gets the length of a list
func (r *redisClient) RLen(key string) int64 {
	return r.client.LLen(r.ctx, key).Val()
}

// RPop removes and returns the last element of a list
func (r *redisClient) RPop(key string) string {
	val, err := r.client.RPop(r.ctx, key).Result()
	if err != nil {
		return ""
	}
	return val
}

// Incr increments a key's value
func (r *redisClient) Incr(key string) error {
	return r.client.Incr(r.ctx, key).Err()
}

// Decr decrements a key's value
func (r *redisClient) Decr(key string) error {
	return r.client.Decr(r.ctx, key).Err()
}

// HIncrBy increments a field in a hash by a given value
func (r *redisClient) HIncrBy(key, field string, incr int64) error {
	return r.client.HIncrBy(r.ctx, key, field, incr).Err()
}

// HGetAll retrieves all fields and values of a hash
func (r *redisClient) HGetAll(key string) map[string]string {
	return r.client.HGetAll(r.ctx, key).Val()
}

// HDel deletes a field from a hash
func (r *redisClient) HDel(key, field string) error {
	return r.client.HDel(r.ctx, key, field).Err()
}

// HGetAndDel retrieves a field value and deletes it atomically
func (r *redisClient) HGetAndDel(key, field string) (string, error) {
	var get *redis.StringCmd
	_, err := r.client.Pipelined(r.ctx, func(pipe redis.Pipeliner) error {
		get = pipe.HGet(r.ctx, key, field)
		pipe.HDel(r.ctx, key, field)
		return nil
	})
	if err != nil {
		return "", err
	}
	return get.Val(), nil
}

// SIsMember checks if a value is a member of a set
func (r *redisClient) SIsMember(key string, value string) bool {
	return r.client.SIsMember(r.ctx, key, value).Val()
}

// SAdd adds members to a set
func (r *redisClient) SAdd(key string, members ...interface{}) error {
	return r.client.SAdd(r.ctx, key, members...).Err()
}

// Exists checks if a key exists
func (r *redisClient) Exists(key string) (bool, error) {
	res, err := r.client.Exists(r.ctx, key).Result()
	if err != nil {
		return false, err
	}
	return res > 0, nil
}

// Rename renames a key
func (r *redisClient) Rename(oldKey, newKey string) error {
	return r.client.Rename(r.ctx, oldKey, newKey).Err()
}

// GetLock acquires a distributed lock
func (r *redisClient) GetLock(key string) (*redsync.Mutex, error) {
	mutex := r.rs.NewMutex(key)
	if err := mutex.Lock(); err != nil {
		return nil, err
	}
	return mutex, nil
}

// ReleaseLock releases a distributed lock
func (r *redisClient) ReleaseLock(key string) error {
	mutex := r.rs.NewMutex(key)
	if ok, err := mutex.Unlock(); !ok || err != nil {
		return err
	}
	return nil
}

func (r *redisClient) Expire(key string, ttl time.Duration) error {
	return r.client.Expire(r.ctx, key, ttl).Err()
}

func (r *redisClient) FlushAll() error {
	return r.client.FlushAll(r.ctx).Err()
}

func (r *redisClient) Pipeline() redis.Pipeliner {
	return r.client.Pipeline()
}
