package main

import (
	"fmt"

	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type DBConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
	Charset  string `mapstructure:"charset"`
}

func NewDBFromConfig(configPath string) (*gorm.DB, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml") // 根据文件格式调整

	err := viper.ReadInConfig()
	if err != nil {
		return nil, err
	}

	var dbConfig DBConfig
	err = viper.Unmarshal(&dbConfig)
	if err != nil {
		return nil, err
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		dbConfig.User, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.Database, dbConfig.Charset)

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
