package redis

import (
	"fmt"
	"os"

	"github.com/go-redis/redis/v8"
	"gopkg.in/yaml.v2"
)

type Redis struct {
	*redis.Client
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

func NewRedis(configPath string) (*Redis, error) {
	// 读取配置文件
	config, err := loadDBConfig(configPath)
	if err != nil {
		return nil, err
	}

	// 连接Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     config.Addr,
		Password: config.Password,
		DB:       config.DB,
	})
	return &Redis{rdb}, nil
}

// loadDBConfig 从YAML文件加载数据库配置
func loadDBConfig(path string) (*RedisConfig, error) {
	// absPath, err := filepath.Abs("./conf/db")
	// if err != nil {
	// 	fmt.Println("获取绝对路径失败:", err)
	// 	return nil, err
	// }
	// fmt.Println("配置文件路径:", absPath)
	// path = filepath.Join(absPath, path)
	fmt.Println("配置文件路径:", path)
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config RedisConfig
	err = yaml.Unmarshal(file, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}
