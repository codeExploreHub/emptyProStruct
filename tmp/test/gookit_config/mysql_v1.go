package main

import (
	"fmt"

	"github.com/gookit/config/v2"
	"github.com/gookit/config/v2/yamlv3"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type DBConfig struct {
	Host     string `config:"host"`
	Port     string `config:"port"`
	User     string `config:"user"`
	Password string `config:"password"`
	Database string `config:"database"`
	Charset  string `config:"charset"`
}

func NewDBFromConfig(configPath string) (*gorm.DB, error) {
	// 初始化配置
	config.WithOptions(config.ParseEnv)
	config.AddDriver(yamlv3.Driver) // 支持 YAML，也可以换成其他格式的驱动

	// 加载配置文件
	err := config.LoadFiles(configPath)
	if err != nil {
		return nil, err
	}

	// 绑定配置到结构体
	var dbConfig DBConfig
	err = config.BindStruct("", &dbConfig)
	if err != nil {
		return nil, err
	}

	// 构建 DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		dbConfig.User, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.Database, dbConfig.Charset)

	// 连接数据库
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db, nil
}

func main() {
	db, err := NewDBFromConfig("config.yaml")
	if err != nil {
		panic(err)
	}
	fmt.Println(db)
	fmt.Println("数据库连接成功！")
}
