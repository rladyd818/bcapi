package utility

import (
	_ "bcapi/app"
	bmlcommon "bcapi/com/bizmodels/common"
	"encoding/json"
	"strings"
	"time"

	"github.com/go-redis/redis"
)

// RedisClient : struct
type RedisClient struct {
	c *redis.Client
}

// RedisClusterClient : struct
type RedisClusterClient struct {
	c *redis.ClusterClient
}

// RedisInit : get the redis client
func RedisInit() *RedisClient {

	var RClient = &RedisClient{}

	if strings.Compare(bmlcommon.GetConfig().RedisMode, "S") == 0 {
		c := redis.NewClient(&redis.Options{
			Addr:     bmlcommon.GetConfig().RedisServerIP[0],
			Password: bmlcommon.GetConfig().RedisServerPassword,
			DB:       0,
			// DialTimeout:  time.Second,
			// ReadTimeout:  time.Second,
			// WriteTimeout: time.Second,
			PoolSize: 80,
		})

		if err := c.Ping().Err(); err != nil {
			// panic("Unable to connect to redis " + err.Error())
			return nil
		}
		RClient.c = c
	}

	if strings.Compare(bmlcommon.GetConfig().RedisMode, "E") == 0 {

		opt, err := redis.ParseURL("redis://mafia-prd:reappay@mafia!@#$1234@elasticache-mafia-bnd-prd-0001-001.elasticache-mafia-bnd-prd.ctxb30.apn2.cache.amazonaws.com:6379/<db>")
		if err != nil {
			return nil
			// panic("Unable to connect to redis ParseURL" + err.Error())
		}

		c := redis.NewClient(opt)

		if err := c.Ping().Err(); err != nil {
			return nil
			// panic("Unable to connect to redis " + err.Error())
		}
		RClient.c = c
	}

	// if strings.Compare(bmlcommon.GetConfig().RedisMode, "C") == 0 {
	// 	var RClusterClient = &RedisClusterClient{}
	// 	c := redis.NewClusterClient(&redis.ClusterOptions{
	// 		Addrs:    bmlcommon.GetConfig().RedisServerIP,
	// 		Password: bmlcommon.GetConfig().RedisServerPassword,
	// 	})
	// 	if err := c.Ping().Err(); err != nil {
	// 		panic("Unable to connect to redis " + err.Error())
	// 	}
	// 	RClusterClient.c = c
	// 	return RClusterClient
	// }

	return RClient
}

// GetKey get key
func (pClient *RedisClient) GetKey(key string, src interface{}) error {
	val, err := pClient.c.Get(key).Result()
	if err == redis.Nil || err != nil {
		return err
	}
	err = json.Unmarshal([]byte(val), &src)
	if err != nil {
		return err
	}
	return nil
}

// SetKey set key
func (pClient *RedisClient) SetKey(key string, value interface{}, expiration time.Duration) error {
	cacheEntry, err := json.Marshal(value)
	if err != nil {
		return err
	}
	err = pClient.c.Set(key, cacheEntry, expiration).Err()
	if err != nil {
		return err
	}
	return nil
}

func (pClient *RedisClient) HMSet(key string, hm map[string]interface{}) error {
	err := pClient.c.HMSet(key, hm).Err()
	if err != nil {
		return err
	}
	return nil
}

func (pClient *RedisClient) HSet(key string, fields string, value interface{}) error {
	cacheEntry, err := json.Marshal(value)
	if err != nil {
		return err
	}
	err = pClient.c.HSet(key, fields, cacheEntry).Err()
	if err != nil {
		return err
	}
	return nil
}

func (pClient *RedisClient) HGet(key string, fields string, src interface{}) error {
	val, err := pClient.c.HGet(key, fields).Result()
	if err == redis.Nil || err != nil {
		return err
	}
	err = json.Unmarshal([]byte(val), &src)
	if err != nil {
		return err
	}
	return nil
}

func (pClient *RedisClient) HDel(key string, fields ...string) error {
	err := pClient.c.HDel(key, fields...).Err()
	if err != nil {
		return err
	}
	return nil
}

func (pClient *RedisClient) HGetAll(key string) (map[string]string, error) {
	val, err := pClient.c.HGetAll(key).Result()
	if err == redis.Nil || err != nil {
		return nil, err
	}
	return val, nil
}

func (pClient *RedisClient) HIncrBy(key string, fields string, incr int64) error {
	err := pClient.c.HIncrBy(key, fields, incr).Err()
	if err != nil {
		return err
	}
	return nil
}

func (pClient *RedisClient) HExists(key string, fields string) (bool, error) {
	res := pClient.c.HExists(key, fields)
	return res.Result()
}

func (pClient *RedisClient) HLen(key string) (int64, error) {
	res := pClient.c.HLen(key)
	return res.Result()
}

// DelKey delete key
func (pClient *RedisClient) DelKey(key string) error {
	err := pClient.c.Del(key).Err()
	if err != nil {
		return err
	}
	return nil
}

// DelKeys delete keys
func (pClient *RedisClient) DelKeys(keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	err := pClient.c.Del(keys...).Err()
	if err != nil {
		return err
	}
	return nil
}

// Keys search keys with the given pattern
func (pClient *RedisClient) Keys(pattern string) ([]string, error) {
	return pClient.c.Keys(pattern).Result()
}

// Rename rename key
func (pClient *RedisClient) Rename(key string, newKey string) error {
	return pClient.c.Rename(key, newKey).Err()
}

// Close :
func (pClient *RedisClient) Close() {
	pClient.c.Close()
}

// RedisClusterClientInit : get the redis client
func RedisClusterClientInit() *RedisClusterClient {

	var RClusterClient = &RedisClusterClient{}

	if strings.Compare(bmlcommon.GetConfig().RedisMode, "C") == 0 {
		c := redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:    bmlcommon.GetConfig().RedisServerIP,
			Password: bmlcommon.GetConfig().RedisServerPassword,
		})
		if err := c.Ping().Err(); err != nil {
			return nil
			// panic("Unable to connect to redis " + err.Error())
		}
		RClusterClient.c = c
	}

	return RClusterClient
}

// GetKey get key
func (pClient *RedisClusterClient) GetKey(key string, src interface{}) error {
	val, err := pClient.c.Get(key).Result()
	if err == redis.Nil || err != nil {
		return err
	}
	err = json.Unmarshal([]byte(val), &src)
	if err != nil {
		return err
	}
	return nil
}

// SetKey set key
func (pClient *RedisClusterClient) SetKey(key string, value interface{}, expiration time.Duration) error {
	cacheEntry, err := json.Marshal(value)
	if err != nil {
		return err
	}
	err = pClient.c.Set(key, cacheEntry, expiration).Err()
	if err != nil {
		return err
	}
	return nil
}

// DelKey delete key
func (pClient *RedisClusterClient) DelKey(key string) error {
	err := pClient.c.Del(key).Err()
	if err != nil {
		return err
	}
	return nil
}

// Keys search keys with the given pattern
func (pClient *RedisClusterClient) Keys(pattern string) ([]string, error) {
	return pClient.c.Keys(pattern).Result()
}

// Rename rename key
func (pClient *RedisClusterClient) Rename(key string, newKey string) error {
	return pClient.c.Rename(key, newKey).Err()
}

// Close :
func (pClient *RedisClusterClient) Close() {
	pClient.c.Close()
}
