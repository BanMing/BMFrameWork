package redisstorage

import (
	"soccer/internal/config"
	"soccer/internal/redis"
)

const (
	Login_Redis  = "LoginRedis"
	Global_Redis = "GlobalRedis"
	Backs_Redis  = "BacksRedis"
)

func InitLoginConfig() {
	redisConf := &redis.RedisConfig{Addr: config.Content.String("loginRedis_addr"),
		Passwd: config.Content.String("loginRedis_passwd"), DB: config.Content.Int("loginRedis_db"), PoolSize: 10, Name: Login_Redis}
	redis.InitRedisManager(redisConf)
}

func LoginRedis() *redis.Redis {
	return redis.RedisMgr.GetRedis(Login_Redis)
}

func InitGlobalConfig() {
	redisConf := &redis.RedisConfig{Addr: config.Content.String("globalRedis_addr"),
		Passwd: config.Content.String("globalRedis_passwd"), DB: config.Content.Int("globalRedis_db"), PoolSize: 10, Name: Global_Redis}
	redis.InitRedisManager(redisConf)
}

func GlobalRedis() *redis.Redis {
	return redis.RedisMgr.GetRedis(Global_Redis)
}

func InitBacksConfig() {
	redisConf := &redis.RedisConfig{Addr: config.Content.String("backsRedis_addr"),
		Passwd: config.Content.String("backsRedis_passwd"), DB: config.Content.Int("backsRedis_db"), PoolSize: 10, Name: Backs_Redis}
	redis.InitRedisManager(redisConf)
}

func BacksRedis() *redis.Redis {
	return redis.RedisMgr.GetRedis(Backs_Redis)
}
