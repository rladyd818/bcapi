package utility

import (
	"encoding/json"
	"time"

	"github.com/go-redis/redis"
)

// 패키지 로드시 초기화
func init() {
	// 개발/운영모드 환경설정 가져오기
	useConfig = GetConfig()
}

// RedisClient : struct
type RedisClient struct {
	//c *redis.Client
	c *redis.ClusterClient
}

// RedisInit : get the redis client
func RedisInit() *RedisClient {
	var RClient = &RedisClient{}
	//c := redis.NewClient(&redis.Options{
	//	Addr:     useConfig.RedisServerIP[0] + ":" + useConfig.RedisServerPort[0],
	//	Password: useConfig.RedisServerPassword,
	//	DB:       0,
	//	// DialTimeout:  time.Second,
	//	// ReadTimeout:  time.Second,
	//	// WriteTimeout: time.Second,
	//	PoolSize: 80,
	//})
	//
	//if err := c.Ping().Err(); err != nil {
	//	panic("Unable to connect to redis " + err.Error())
	//}
	//RClient.c = c

	c := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs:    useConfig.RedisServerIP,
		Password: useConfig.RedisServerPassword,
	})
	if err := c.Ping().Err(); err != nil {
		panic("Unable to connect to redis " + err.Error())
	}
	RClient.c = c
	return RClient
}

//GetKey get key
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

//SetKey set key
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

//DelKey delete key
func (pClient *RedisClient) DelKey(key string) error {
	err := pClient.c.Del(key).Err()
	if err != nil {
		return err
	}
	return nil
}

//Close :
func (pClient *RedisClient) Close() {
	pClient.c.Close()
}
