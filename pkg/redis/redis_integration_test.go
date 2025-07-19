package redis

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	testRedisHost     = "localhost"
	testRedisPort     = 6379
	testRedisPassword = "" // Set if your local Redis uses AUTH
)

/*
1. Install Docker Desktop

2. Run Redis
	`docker run --name local-redis-test -d -p 6379:6379 redis:latest`

3. Stop
	`docker stop local-redis-test`

4. Remove
	`docker rm local-redis-test`

*/

func setupTestClient(t *testing.T) RedisClient {
	client, err := NewRedisClient(testRedisHost, testRedisPort, testRedisPassword)
	require.NoError(t, err)
	return client
}

func flushAll(t *testing.T, client RedisClient) {
	// Direct flush (for integration test) using the underlying go-redis client
	// Not exposed in interface, so cast and use for testing only
	rc := client.(*redisClient)
	require.NoError(t, rc.client.FlushAll(rc.ctx).Err())
}

func TestIntegration_RedisClient(t *testing.T) {
	client := setupTestClient(t)
	flushAll(t, client)

	// String operations
	require.NoError(t, client.Set("foo", "bar"))
	val, err := client.Get("foo")
	require.NoError(t, err)
	require.Equal(t, "bar", val)

	require.NoError(t, client.SetEx("exp", "baz", 1*time.Second))
	val, err = client.Get("exp")
	require.NoError(t, err)
	require.Equal(t, "baz", val)
	time.Sleep(1100 * time.Millisecond)
	_, err = client.Get("exp")
	require.Error(t, err)

	// Del and Exists
	require.NoError(t, client.Set("delkey", "gone"))
	exists, err := client.Exists("delkey")
	require.NoError(t, err)
	require.True(t, exists)
	require.NoError(t, client.Del("delkey"))
	exists, err = client.Exists("delkey")
	require.NoError(t, err)
	require.False(t, exists)

	// List operations
	require.NoError(t, client.LPush("mylist", "v1", "v2", "v3"))
	require.Equal(t, int64(3), client.LLen("mylist"))
	require.ElementsMatch(t, []string{"v3", "v2", "v1"}, client.LRange("mylist"))
	require.Equal(t, "v3", client.LPop("mylist"))
	require.Equal(t, int64(2), client.LLen("mylist"))

	// Counter operations
	require.NoError(t, client.Set("counter", "10"))
	require.NoError(t, client.Incr("counter"))
	val, err = client.Get("counter")
	require.NoError(t, err)
	require.Equal(t, "11", val)
	require.NoError(t, client.Decr("counter"))
	val, err = client.Get("counter")
	require.NoError(t, err)
	require.Equal(t, "10", val)

	// Hash operations
	require.NoError(t, client.HIncrBy("h", "f", 2))
	require.Equal(t, map[string]string{"f": "2"}, client.HGetAll("h"))
	require.NoError(t, client.HDel("h", "f"))
	require.Equal(t, map[string]string{}, client.HGetAll("h"))

	// HGetAndDel
	require.NoError(t, client.HIncrBy("h2", "f2", 7))
	val, err = client.HGetAndDel("h2", "f2")
	require.NoError(t, err)
	require.Equal(t, "7", val)
	require.Equal(t, map[string]string{}, client.HGetAll("h2"))

	// Set operations
	require.NoError(t, client.SAdd("set1", "a", "b"))
	require.True(t, client.SIsMember("set1", "a"))
	require.False(t, client.SIsMember("set1", "c"))

	// Rename
	require.NoError(t, client.Set("old", "val"))
	require.NoError(t, client.Rename("old", "new"))
	val, err = client.Get("new")
	require.NoError(t, err)
	require.Equal(t, "val", val)

	// Locking (redsync)
	//TODO Test if needed
}
